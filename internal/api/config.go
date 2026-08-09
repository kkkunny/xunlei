package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	request "github.com/imroc/req/v3"
)

type ConfigRequest struct {
	PanAuth     string  `json:"-"`
	RunnerCount *uint8  `json:"runner_count,omitempty"`
	SpeedLimit  *uint64 `json:"speed_limit,omitempty"` // 单位：Byte
}

type ConfigResponse struct {
	RunnerCount         uint8    `json:"runner_count"`
	SpeedLimit          uint64   `json:"speed_limit"` // 单位：Byte
	SingleTaskMaxMB     uint64   `json:"single_task_max_mb"`
	SingleTaskReserveMB uint64   `json:"single_task_reserve_mb"`
	OverallShareMaxMB   uint64   `json:"overall_share_max_mb"`
	DownloadPaths       []string `json:"download_paths"`
}

// Config 配置
func Config(ctx context.Context, addr string, req *ConfigRequest) (*ConfigResponse, error) {
	path, err := url.JoinPath(addr, "webman", "3rdparty", "pan-xunlei-com", "index.cgi", "drive", "config")
	if err != nil {
		return nil, err
	}

	var bizResp ConfigResponse
	r := request.C().SetTimeout(time.Second * 5).R().SetContext(ctx).
		SetQueryParams(map[string]string{
			"pan_auth": req.PanAuth,
		}).
		SetBodyJsonMarshal(req).
		SetSuccessResult(&bizResp)
	var resp *request.Response
	if req.RunnerCount != nil || req.SpeedLimit != nil {
		resp, err = r.Post(path)
	} else {
		resp, err = r.Get(path)
	}
	if err != nil {
		return nil, err
	} else if resp.GetStatusCode() != http.StatusOK {
		return nil, fmt.Errorf("unknown http error: StatusCode=%d, Status=%s", resp.GetStatusCode(), resp.GetStatus())
	}
	return &bizResp, nil
}
