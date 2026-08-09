package dto

type Config struct {
	RunnerCount         uint8    `json:"runner_count"`
	SpeedLimit          uint64   `json:"speed_limit"` // 单位：Byte
	SingleTaskMaxMB     uint64   `json:"single_task_max_mb"`
	SingleTaskReserveMB uint64   `json:"single_task_reserve_mb"`
	OverallShareMaxMB   uint64   `json:"overall_share_max_mb"`
	DownloadPaths       []string `json:"download_paths"`
}
