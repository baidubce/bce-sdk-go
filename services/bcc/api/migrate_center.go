/*
 * Copyright 2026 Baidu, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License"); you may not use this file
 * except in compliance with the License. You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software distributed under the
 * License is distributed on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND,
 * either express or implied. See the License for the specific language governing permissions
 * and limitations under the License.
 */

// migrate_center.go - the MigrateCenter APIs definition supported by the BCC service
package api

import (
	"github.com/baidubce/bce-sdk-go/bce"
	"github.com/baidubce/bce-sdk-go/http"
)

// migrateCenterActionURI is the unified URI of all MigrateCenter open api.
// All actions are routed by the "action" query parameter on root path.
const migrateCenterActionURI = "/"

// doMigrateCenterAction builds the common action-style request, sends it and
// checks the failure. Callers should close resp.Body() when the action has no
// response body, or use resp.ParseJsonBody which closes it automatically.
func doMigrateCenterAction(cli bce.Client, action string, reqBody *bce.Body) (
	*bce.BceResponse, error) {
	req := &bce.BceRequest{}
	req.SetUri(migrateCenterActionURI)
	req.SetMethod(http.POST)
	req.SetParam("action", action)
	req.SetBody(reqBody)

	resp := &bce.BceResponse{}
	if err := cli.SendRequest(req, resp); err != nil {
		return nil, err
	}
	if resp.IsFail() {
		return nil, resp.ServiceError()
	}
	return resp, nil
}

// DescribeMigrateSourcesArgs - the arguments to list migrate sources
type DescribeMigrateSourcesArgs struct {
	MigrateSourceIds  []string `json:"migrateSourceIds,omitempty"`
	MigrateSourceName string   `json:"migrateSourceName,omitempty"`
	MigrateStatus     string   `json:"migrateStatus,omitempty"`
	Marker            string   `json:"marker,omitempty"`
	MaxKeys           int      `json:"maxKeys,omitempty"`
}

// DeleteMigrateSourcesArgs - the arguments to delete migrate sources
type DeleteMigrateSourcesArgs struct {
	MigrateSourceIds []string `json:"migrateSourceIds"`
}

// CreateMigrateTaskArgs - the arguments to create migrate task
type CreateMigrateTaskArgs struct {
	MigrateTaskName       string            `json:"migrateTaskName,omitempty"`
	MigrateTaskNamePrefix string            `json:"migrateTaskNamePrefix,omitempty"`
	MigrateSourceIds      []string          `json:"migrateSourceIds"`
	MaxBandwidthInMbps    *int              `json:"maxBandwidthInMbps,omitempty"`
	TargetType            string            `json:"targetType"`
	InstanceId            string            `json:"instanceId,omitempty"`
	RegionId              string            `json:"regionId"`
	ZoneName              string            `json:"zoneName"`
	NetMode               string            `json:"netMode"`
	SubnetId              string            `json:"subnetId,omitempty"`
	SecurityGroupId       string            `json:"securityGroupId,omitempty"`
	ImageName             string            `json:"imageName,omitempty"`
	ImageNamePrefix       string            `json:"imageNamePrefix,omitempty"`
	Disks                 []MigrateDiskInfo `json:"disks,omitempty"`
	AutoIncrementalSync   bool              `json:"autoIncrementalSync,omitempty"`
	SyncFrequencyUnit     string            `json:"syncFrequencyUnit,omitempty"`
	SyncFrequencyPeriod   *int              `json:"syncFrequencyPeriod,omitempty"`
	EnableImageInspection bool              `json:"enableImageInspection,omitempty"`
	SendNotification      bool              `json:"sendNotification,omitempty"`
}

// MigrateDiskInfo - the disk config of one migrate source in create task request.
// NOTE: it is named MigrateDiskInfo instead of DiskInfo to avoid conflicting with
// the existing DiskInfo in model.go, which means available disk spec.
type MigrateDiskInfo struct {
	MigrateSourceId string      `json:"migrateSourceId,omitempty"`
	DiskModels      []DiskModel `json:"diskModels,omitempty"`
}

// MigrateTaskIdsArgs - the arguments to delete/start/pause migrate tasks
type MigrateTaskIdsArgs struct {
	MigrateTaskIds []string `json:"migrateTaskIds"`
}

// StartIncrementalMigrateArgs - the arguments to start incremental migrate
type StartIncrementalMigrateArgs struct {
	MigrateTaskIds []string `json:"migrateTaskIds"`
}

// FinishIncrementalMigrateArgs - the arguments to finish incremental migrate
type FinishIncrementalMigrateArgs struct {
	MigrateTaskIds []string `json:"migrateTaskIds"`
	LastSync       bool     `json:"lastSync,omitempty"`
}

// DescribeMigrateTasksArgs - the arguments to list migrate tasks
type DescribeMigrateTasksArgs struct {
	MigrateTaskIds   []string `json:"migrateTaskIds,omitempty"`
	MigrateTaskName  string   `json:"migrateTaskName,omitempty"`
	MigrateSourceId  string   `json:"migrateSourceId,omitempty"`
	ConnectionStatus string   `json:"connectionStatus,omitempty"`
	TaskStatus       string   `json:"taskStatus,omitempty"`
	Marker           string   `json:"marker,omitempty"`
	MaxKeys          int      `json:"maxKeys,omitempty"`
}

// DescribeMigrateSourcesResult - the result of list migrate sources
type DescribeMigrateSourcesResult struct {
	Marker         string               `json:"marker"`
	IsTruncated    bool                 `json:"isTruncated"`
	NextMarker     string               `json:"nextMarker"`
	MaxKeys        int                  `json:"maxKeys"`
	MigrateSources []MigrateSourceModel `json:"migrateSources"`
}

// MigrateSourceModel - the migrate source detail
type MigrateSourceModel struct {
	MigrateSourceId          string      `json:"migrateSourceId"`
	MigrateSourceName        string      `json:"migrateSourceName"`
	Status                   string      `json:"status"`
	Ip                       string      `json:"ip"`
	OsType                   string      `json:"osType"`
	BootMode                 string      `json:"bootMode"`
	OsArch                   string      `json:"osArch"`
	MigrateSourceCpu         int         `json:"migrateSourceCpu"`
	MigrateSourceMemoryInGiB int         `json:"migrateSourceMemoryInGiB"`
	LastTaskId               string      `json:"lastTaskId"`
	MigrateSourceDisk        []DiskModel `json:"migrateSourceDisk"`
}

// DiskModel - the disk detail of migrate source
type DiskModel struct {
	Device              string           `json:"device"`
	DeviceCapacityInGiB int              `json:"deviceCapacityInGiB"`
	MountPoint          string           `json:"mountPoint"`
	Partitions          []PartitionModel `json:"partitions"`
}

// PartitionModel - the partition detail of a disk
type PartitionModel struct {
	Partition              string `json:"partition"`
	PartitionCapacityInGiB int    `json:"partitionCapacityInGiB"`
	MountPoint             string `json:"mountPoint"`
}

// CreateMigrateTaskResult - the result of create migrate task
type CreateMigrateTaskResult struct {
	MigrateTaskIds []string `json:"migrateTaskIds"`
}

// DescribeMigrateTasksResult - the result of list migrate tasks
type DescribeMigrateTasksResult struct {
	Marker       string             `json:"marker"`
	IsTruncated  bool               `json:"isTruncated"`
	NextMarker   string             `json:"nextMarker"`
	MaxKeys      int                `json:"maxKeys"`
	MigrateTasks []MigrateTaskModel `json:"migrateTasks"`
}

// MigrateTaskModel - the migrate task detail
type MigrateTaskModel struct {
	MigrateTaskId      string `json:"migrateTaskId"`
	MigrateTaskName    string `json:"migrateTaskName"`
	ConnectStatus      string `json:"connectStatus"`
	TaskStatus         string `json:"taskStatus"`
	TaskRate           string `json:"taskRate"`
	TaskCompletionTime string `json:"taskCompletionTime"`
	MigrateProduct     string `json:"migrateProduct"`
	VpcId              string `json:"vpcId"`
	SubnetId           string `json:"subnetId"`
	SecurityGroupId    string `json:"securityGroupId"`
	TransitInstance    string `json:"transitInstance"`
	SourceIp           string `json:"sourceIp"`
	DestinationIp      string `json:"destinationIp"`
	InstanceId         string `json:"instanceId"`
	ImageId            string `json:"imageId"`
}

// DescribeMigrateSources - list migrate sources with marker pagination
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - *DescribeMigrateSourcesResult: the result of list migrate sources
//   - error: nil if success otherwise the specific error
func DescribeMigrateSources(cli bce.Client, reqBody *bce.Body) (*DescribeMigrateSourcesResult, error) {
	resp, err := doMigrateCenterAction(cli, "DescribeMigrateSources", reqBody)
	if err != nil {
		return nil, err
	}

	result := &DescribeMigrateSourcesResult{}
	if err := resp.ParseJsonBody(result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteMigrateSources - delete migrate sources
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - error: nil if success otherwise the specific error
func DeleteMigrateSources(cli bce.Client, reqBody *bce.Body) error {
	resp, err := doMigrateCenterAction(cli, "DeleteMigrateSources", reqBody)
	if err != nil {
		return err
	}
	resp.Body().Close()
	return nil
}

// CreateMigrateTask - create one or more migrate tasks
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - *CreateMigrateTaskResult: the migrate task ids created
//   - error: nil if success otherwise the specific error
func CreateMigrateTask(cli bce.Client, reqBody *bce.Body) (*CreateMigrateTaskResult, error) {
	resp, err := doMigrateCenterAction(cli, "CreateMigrateTask", reqBody)
	if err != nil {
		return nil, err
	}

	result := &CreateMigrateTaskResult{}
	if err := resp.ParseJsonBody(result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteMigrateTasks - delete migrate tasks
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - error: nil if success otherwise the specific error
func DeleteMigrateTasks(cli bce.Client, reqBody *bce.Body) error {
	resp, err := doMigrateCenterAction(cli, "DeleteMigrateTasks", reqBody)
	if err != nil {
		return err
	}
	resp.Body().Close()
	return nil
}

// StartMigrateTask - start migrate tasks
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - error: nil if success otherwise the specific error
func StartMigrateTask(cli bce.Client, reqBody *bce.Body) error {
	resp, err := doMigrateCenterAction(cli, "StartMigrateTask", reqBody)
	if err != nil {
		return err
	}
	resp.Body().Close()
	return nil
}

// PauseMigrateTask - pause migrate tasks
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - error: nil if success otherwise the specific error
func PauseMigrateTask(cli bce.Client, reqBody *bce.Body) error {
	resp, err := doMigrateCenterAction(cli, "PauseMigrateTask", reqBody)
	if err != nil {
		return err
	}
	resp.Body().Close()
	return nil
}

// StartIncrementalMigrate - start incremental migrate of tasks
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - error: nil if success otherwise the specific error
func StartIncrementalMigrate(cli bce.Client, reqBody *bce.Body) error {
	resp, err := doMigrateCenterAction(cli, "StartIncrementalMigrate", reqBody)
	if err != nil {
		return err
	}
	resp.Body().Close()
	return nil
}

// FinishIncrementalMigrate - finish incremental migrate of tasks
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - error: nil if success otherwise the specific error
func FinishIncrementalMigrate(cli bce.Client, reqBody *bce.Body) error {
	resp, err := doMigrateCenterAction(cli, "FinishIncrementalMigrate", reqBody)
	if err != nil {
		return err
	}
	resp.Body().Close()
	return nil
}

// DescribeMigrateTasks - list migrate tasks with marker pagination
//
// PARAMS:
//   - cli: the client agent which can perform sending request
//   - reqBody: http request body
//
// RETURNS:
//   - *DescribeMigrateTasksResult: the result of list migrate tasks
//   - error: nil if success otherwise the specific error
func DescribeMigrateTasks(cli bce.Client, reqBody *bce.Body) (*DescribeMigrateTasksResult, error) {
	resp, err := doMigrateCenterAction(cli, "DescribeMigrateTasks", reqBody)
	if err != nil {
		return nil, err
	}

	result := &DescribeMigrateTasksResult{}
	if err := resp.ParseJsonBody(result); err != nil {
		return nil, err
	}
	return result, nil
}
