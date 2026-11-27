package update

import (
	"dst-admin-go/internal/service/dstConfig"
)

type WindowUpdate struct {
	dstConfig dstConfig.Config
}

func NewWindowUpdate(dstConfig dstConfig.Config) *WindowUpdate {
	return &WindowUpdate{
		dstConfig: dstConfig,
	}
}

func (u WindowUpdate) Update(clusterName string) error {
	config, err := u.dstConfig.GetDstConfig(clusterName)
	if err != nil {
		return err
	}
	return runGameUpdate(clusterName, config)
}
