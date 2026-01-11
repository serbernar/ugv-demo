package domain

import "time"

type TelemetryBatch struct {
	RobotID  string           `json:"robot_id"`
	DeviceID string           `json:"device_id"`
	BootID   string           `json:"boot_id"`
	SeqFrom  uint64           `json:"seq_from"`
	SeqTo    uint64           `json:"seq_to"`
	SentAt   string           `json:"sent_at"`
	Events   []TelemetryEvent `json:"events"`
}

type TelemetryEvent struct {
	EventID string `json:"event_id"`
	TS      string `json:"ts"`
	Type    string `json:"type"` // "heartbeat" | "odom" | "error"
	Payload any    `json:"payload"`
}

type RobotState struct {
	RobotID   string    `json:"robot_id"`
	UpdatedAt time.Time `json:"updated_at"`
	LastSeq   uint64    `json:"last_seq"`
	Online    bool      `json:"online"`

	UptimeSec uint64  `json:"uptime_sec"`
	Battery   float64 `json:"battery"`

	X   float64 `json:"x"`
	Y   float64 `json:"y"`
	Yaw float64 `json:"yaw"`
	Vx  float64 `json:"vx"`
	Wz  float64 `json:"wz"`
}

type Command struct {
	CommandID string         `json:"command_id"`
	RobotID   string         `json:"robot_id"`
	CreatedAt time.Time      `json:"created_at"`
	Type      string         `json:"type"`
	Params    map[string]any `json:"params"`
	TTLsec    uint64         `json:"ttl_sec"`
}

type CommandAck struct {
	CommandID string    `json:"command_id"`
	RobotID   string    `json:"robot_id"`
	AckAt     time.Time `json:"ack_at"`
	Status    string    `json:"status"` // "ok" | "error"
	Reason    string    `json:"reason"`
}
