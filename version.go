package xunlei

import (
	"context"

	"github.com/kkkunny/xunlei/internal/api"
)

// Version 获取版本号
func (cli *Client) Version(ctx context.Context) (string, error) {
	resp, err := api.GetLauncherStatus(ctx, cli.addr)
	if err != nil {
		return "", err
	}
	return resp.RunningVersion, nil
}
