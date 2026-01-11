package domain

import "time"

type Store interface {
	UpsertState(state RobotState)
	GetState(robotID string) (RobotState, bool)

	EnqueueCommand(cmd Command)
	DequeueCommand(robotID string, wait time.Duration) (Command, error)

	AddAck(ack CommandAck)
}

type Service struct {
	st Store
}

func NewService(st Store) *Service {
	return &Service{st: st}
}

func (s *Service) ApplyTelemetry(batch TelemetryBatch) RobotState {
	st, _ := s.st.GetState(batch.RobotID)
	if st.RobotID == "" {
		st.RobotID = batch.RobotID
	}
	st.UpdatedAt = time.Now().UTC()
	st.LastSeq = batch.SeqTo
	st.Online = true

	for _, ev := range batch.Events {
		switch ev.Type {
		case "heartbeat":
			if m, ok := ev.Payload.(map[string]any); ok {
				if v, ok := m["uptime_sec"].(float64); ok {
					st.UptimeSec = uint64(v)
				}
				if v, ok := m["battery"].(float64); ok {
					st.Battery = v
				}
			}
		case "odom":
			if m, ok := ev.Payload.(map[string]any); ok {
				st.X = getf(m, "x", st.X)
				st.Y = getf(m, "y", st.Y)
				st.Yaw = getf(m, "yaw", st.Yaw)
				st.Vx = getf(m, "vx", st.Vx)
				st.Wz = getf(m, "wz", st.Wz)
			}
		}
	}

	s.st.UpsertState(st)
	return st
}

func getf(m map[string]any, k string, def float64) float64 {
	if v, ok := m[k]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return def
}
