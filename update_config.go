package xunlei

import (
	"context"
	"strings"

	"github.com/kkkunny/xunlei/dto"
	"github.com/kkkunny/xunlei/internal/api"
)

// UpdateConfig 更新配置
func (cli *Client) UpdateConfig(ctx context.Context, runnerCount *uint8, speedLimit *uint64) (*dto.Config, error) {
	var resp *api.ConfigResponse
	err := cli.requestWithCheckAuth(ctx, func() (err error) {
		resp, err = api.Config(ctx, cli.addr, &api.ConfigRequest{
			PanAuth:     cli.panAuth,
			RunnerCount: runnerCount,
			SpeedLimit:  speedLimit,
		})
		if err != nil && strings.Contains(err.Error(), "402 Payment Required") {
			return errPanAuthExpired
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return &dto.Config{
		RunnerCount:         resp.RunnerCount,
		SpeedLimit:          resp.SpeedLimit,
		SingleTaskMaxMB:     resp.SingleTaskMaxMB,
		SingleTaskReserveMB: resp.SingleTaskReserveMB,
		OverallShareMaxMB:   resp.OverallShareMaxMB,
		DownloadPaths:       resp.DownloadPaths,
	}, nil
}
