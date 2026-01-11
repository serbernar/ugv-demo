use anyhow::{Context, Result};
use clap::Parser;
use rand::Rng;
use reqwest::StatusCode;
use serde::{Deserialize, Serialize};
use serde_json::json;
use std::time::{Duration, Instant};
use tokio::time::sleep;
use uuid::Uuid;

#[derive(Parser, Debug, Clone)]
#[command(name = "ugv-client", about = "UGV edge-agent emulator (telemetry + command poll + ack)")]
struct Args {
    /// Base URL of server, e.g. http://127.0.0.1:8080
    #[arg(long, env = "SERVER_URL", default_value = "http://127.0.0.1:8080")]
    server_url: String,

    /// Robot ID
    #[arg(long, env = "ROBOT_ID", default_value = "R1")]
    robot_id: String,

    /// Device ID (static id of the agent device)
    #[arg(long, env = "DEVICE_ID", default_value = "dev-001")]
    device_id: String,

    /// Telemetry interval in milliseconds
    #[arg(long, env = "TELEMETRY_MS", default_value_t = 1000)]
    telemetry_ms: u64,

    /// Long-poll wait seconds (should match server wait, safe to set <= 25)
    #[arg(long, env = "POLL_WAIT_SEC", default_value_t = 25)]
    poll_wait_sec: u64,

    /// Simulated packet loss probability (0.0..1.0) for telemetry/ack
    #[arg(long, env = "LOSS", default_value_t = 0.0)]
    loss: f64,

    /// Extra artificial delay for telemetry/ack requests (ms)
    #[arg(long, env = "DELAY_MS", default_value_t = 0)]
    delay_ms: u64,

    /// Random jitter added to delay (ms)
    #[arg(long, env = "JITTER_MS", default_value_t = 0)]
    jitter_ms: u64,
}

#[derive(Debug, Serialize)]
struct TelemetryBatch {
    robot_id: String,
    device_id: String,
    boot_id: String,
    seq_from: u64,
    seq_to: u64,
    sent_at: String,
    events: Vec<TelemetryEvent>,
}

#[derive(Debug, Serialize)]
struct TelemetryEvent {
    event_id: String,
    ts: String,
    #[serde(rename = "type")]
    event_type: String,
    payload: serde_json::Value,
}

#[derive(Debug, Deserialize)]
struct Command {
    command_id: String,
    robot_id: String,
    #[serde(rename = "type")]
    cmd_type: String,
    params: serde_json::Value,
    ttl_sec: u64,
    created_at: String,
}

#[tokio::main]
async fn main() -> Result<()> {
    let args = Args::parse();

    let boot_id = format!("boot-{}", Uuid::new_v4());
    eprintln!(
        "ugv-client starting: server_url={}, robot_id={}, device_id={}, boot_id={}",
        args.server_url, args.robot_id, args.device_id, boot_id
    );

    let client = reqwest::Client::builder()
        .timeout(Duration::from_secs(20))
        .build()
        .context("building http client")?;

    let start = Instant::now();
    let mut seq: u64 = 1;

    // Simple synthetic kinematics
    let mut x = 0.0f64;
    let mut y = 0.0f64;
    let mut yaw = 0.0f64;

    loop {
        // 1) telemetry (heartbeat + odom)
        let t_sec = start.elapsed().as_secs();
        let battery = 0.95f64 - (t_sec as f64 * 0.0002); // slow drain

        let vx = 0.6f64;  // m/s
        let wz = 0.05f64; // rad/s

        // Integrate
        yaw += wz * (args.telemetry_ms as f64 / 1000.0);
        x += vx * yaw.cos() * (args.telemetry_ms as f64 / 1000.0);
        y += vx * yaw.sin() * (args.telemetry_ms as f64 / 1000.0);

        let now_iso = iso_now();

        let hb = TelemetryEvent {
            event_id: Uuid::new_v4().to_string(),
            ts: now_iso.clone(),
            event_type: "heartbeat".to_string(),
            payload: json!({
                "uptime_sec": t_sec,
                "battery": battery.max(0.0)
            }),
        };

        let odom = TelemetryEvent {
            event_id: Uuid::new_v4().to_string(),
            ts: now_iso.clone(),
            event_type: "odom".to_string(),
            payload: json!({
                "x": x,
                "y": y,
                "yaw": yaw,
                "vx": vx,
                "wz": wz
            }),
        };

        let batch = TelemetryBatch {
            robot_id: args.robot_id.clone(),
            device_id: args.device_id.clone(),
            boot_id: boot_id.clone(),
            seq_from: seq,
            seq_to: seq + 1,
            sent_at: now_iso.clone(),
            events: vec![hb, odom],
        };
        seq += 2;

        maybe_delay(&args).await;
        if !maybe_drop(&args) {
            if let Err(e) = post_telemetry(&client, &args, &batch).await {
                eprintln!("[telemetry] error: {:#}", e);
            }
        } else {
            eprintln!("[telemetry] dropped (simulated loss)");
        }

        // 2) poll commands + ack (non-blocking-ish)
        // We do it every tick; in real agent it can be separate task.
        if let Err(e) = poll_once_and_ack(&client, &args).await {
            eprintln!("[poll] error: {:#}", e);
        }

        // 3) sleep until next telemetry tick
        sleep(Duration::from_millis(args.telemetry_ms)).await;
    }
}

async fn post_telemetry(client: &reqwest::Client, args: &Args, batch: &TelemetryBatch) -> Result<()> {
    let url = format!("{}/v1/telemetry", args.server_url.trim_end_matches('/'));

    let resp = client
        .post(url)
        .json(batch)
        .send()
        .await
        .context("sending telemetry")?;

    if !resp.status().is_success() {
        let status = resp.status();
        let body = resp.text().await.unwrap_or_default();
        anyhow::bail!("ack bad status: {} body={}", status, body);
    }

    Ok(())
}

async fn poll_once_and_ack(client: &reqwest::Client, args: &Args) -> Result<()> {
    let poll_url = format!(
        "{}/v1/commands/poll?robot_id={}",
        args.server_url.trim_end_matches('/'),
        urlencoding::encode(&args.robot_id)
    );

    let resp = client
        .get(poll_url)
        .send()
        .await
        .context("poll request")?;

    match resp.status() {
        StatusCode::NO_CONTENT => return Ok(()),
        s if s.is_success() => {
            let cmd: Command = resp.json().await.context("decoding command json")?;
            eprintln!(
                "[cmd] received: id={} type={} params={}",
                cmd.command_id,
                cmd.cmd_type,
                cmd.params
            );

            // Emulated execution: always ok for MVP
            let status = "ok";
            let reason = "";

            maybe_delay(args).await;
            if maybe_drop(args) {
                eprintln!("[ack] dropped (simulated loss), command_id={}", cmd.command_id);
                return Ok(());
            }

            let ack_url = format!(
                "{}/v1/robots/{}/commands/ack",
                args.server_url.trim_end_matches('/'),
                urlencoding::encode(&args.robot_id)
            );

            let resp = client
                .post(ack_url)
                .json(&json!({
                    "command_id": cmd.command_id,
                    "status": status,
                    "reason": reason
                }))
                .send()
                .await
                .context("sending ack")?;

            let st = resp.status();
            if st != StatusCode::NO_CONTENT {
                let body = resp.text().await.unwrap_or_default();
                anyhow::bail!("ack bad status: {} body={}", st, body);
            }

            eprintln!("[ack] sent ok");
            Ok(())
        }
        other => {
            let body = resp.text().await.unwrap_or_default();
            anyhow::bail!("poll bad status: {} body={}", other, body);
        }
    }
}

fn maybe_drop(args: &Args) -> bool {
    if args.loss <= 0.0 {
        return false;
    }
    let mut rng = rand::rng();
    rng.random::<f64>() < args.loss
}

async fn maybe_delay(args: &Args) {
    let base = args.delay_ms;
    let jitter = args.jitter_ms;
    if base == 0 && jitter == 0 {
        return;
    }

    let mut rng = rand::rng();
    let extra = if jitter > 0 { rng.random_range(0..=jitter) } else { 0 };
    sleep(Duration::from_millis(base + extra)).await;
}

fn iso_now() -> String {
    // RFC3339-like without pulling chrono dependency.
    // For MVP: use UNIX epoch milliseconds as string? but server expects string -> it just stores.
    // We'll return a simplified ISO-ish: seconds since epoch.
    // Better: add chrono later. For now keep it readable-ish.
    let now = std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .unwrap_or(Duration::from_secs(0));
    // Format: 2026-01-11T... is not required by server; it's stored and not parsed.
    format!("unix:{}.{:03}", now.as_secs(), now.subsec_millis())
}
