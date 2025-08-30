package xunlei

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/samber/lo"

	"github.com/kkkunny/xunlei/dto"
	"github.com/kkkunny/xunlei/internal/api"
	"github.com/kkkunny/xunlei/internal/api/conv"
)

// CreateTask 创建任务
func (cli *Client) CreateTask(ctx context.Context, name string, url string, subFileFilter ...func(file *dto.FileResource) bool) (*dto.TaskInfo, error) {
	resources, err := cli.ListResource(ctx, url)
	if err != nil {
		return nil, err
	} else if len(resources) == 0 {
		return nil, fmt.Errorf("url not found resources")
	}
	resource := resources[0]

	if name == "" {
		name = resource.GetName()
	}

	var subFileFilterFn func(file *dto.FileResource) bool
	if len(subFileFilter) == 0 {
		subFileFilterFn = func(file *dto.FileResource) bool {
			return true
		}
	} else {
		subFileFilterFn = subFileFilter[len(subFileFilter)-1]
	}

	var fileIndexes []int64
	dto.LoopResource(resource, func(r dto.Resource) bool {
		file, ok := r.(*dto.FileResource)
		if !ok {
			return true
		}
		if !subFileFilterFn(file) {
			return true
		}
		fileIndexes = append(fileIndexes, file.FileIndex)
		return true
	})
	if len(fileIndexes) == 0 {
		return nil, fmt.Errorf("no file will download")
	}

	var resp *api.CreateTaskResponse
	err = cli.requestWithCheckAuth(ctx, func() (err error) {
		resp, err = api.CreateTask(ctx, cli.addr, &api.CreateTaskRequest{
			PanAuth:  cli.panAuth,
			Type:     string(dto.TaskTypeUserDownloadURL),
			Space:    cli.getSpace(),
			Name:     name,
			FileName: resource.GetName(),
			FileSize: resource.GetFileSize(),
			Param: api.CreateTaskParam{
				Target:       cli.getSpace(),
				URL:          url,
				SubFileIndex: strings.Join(lo.Map(fileIndexes, func(index int64, _ int) string { return strconv.FormatInt(index, 10) }), ","),
			},
		})
		if err != nil && strings.Contains(err.Error(), "402 Payment Required") {
			return errPanAuthExpired
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return conv.ConvTaskInfoToDTO(&resp.Task)
}
