package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	request "github.com/imroc/req/v3"
)

type GetLauncherStatusResponse struct {
	RunningVersion string `json:"running_version"`
}

// GetLauncherStatus 获取启动器状态
func GetLauncherStatus(ctx context.Context, addr string) (*GetLauncherStatusResponse, error) {
	path, err := url.JoinPath(addr, "webman", "3rdparty", "pan-xunlei-com", "index.cgi", "launcher", "status")
	if err != nil {
		return nil, err
	}

	var bizResp GetLauncherStatusResponse
	resp, err := request.C().SetTimeout(time.Second * 5).R().SetContext(ctx).
		SetSuccessResult(&bizResp).
		Get(path)
	if err != nil {
		return nil, err
	} else if resp.GetStatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unknown http error: StatusCode=%d, Status=%s", resp.GetStatusCode(), resp.GetStatus())
	}
	return &bizResp, nil
}
