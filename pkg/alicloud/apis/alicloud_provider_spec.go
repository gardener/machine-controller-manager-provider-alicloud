// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package api

const (
	// V1alpha1 is the constant for API version of machine controller manager
	V1alpha1 = "mcm.gardener.cloud/v1alpha1"
)

// ProviderSpec is the spec to be used while parsing the calls.
type ProviderSpec struct {
	APIVersion              string              `json:"apiVersion,omitempty"`
	ImageID                 string              `json:"imageID"`
	InstanceType            string              `json:"instanceType"`
	Region                  string              `json:"region"`
	ZoneID                  string              `json:"zoneID,omitempty"`
	SecurityGroupID         string              `json:"securityGroupID,omitempty"`
	VSwitchID               string              `json:"vSwitchID"`
	PrivateIPAddress        string              `json:"privateIPAddress,omitempty"`
	SystemDisk              *AlicloudSystemDisk `json:"systemDisk,omitempty"`
	DataDisks               []AlicloudDataDisk  `json:"dataDisks,omitempty"`
	InstanceChargeType      string              `json:"instanceChargeType,omitempty"`
	InternetChargeType      string              `json:"internetChargeType,omitempty"`
	InternetMaxBandwidthIn  *int                `json:"internetMaxBandwidthIn,omitempty"`
	InternetMaxBandwidthOut *int                `json:"internetMaxBandwidthOut,omitempty"`
	SpotStrategy            string              `json:"spotStrategy,omitempty"`
	IoOptimized             string              `json:"IoOptimized,omitempty"`
	Tags                    map[string]string   `json:"tags,omitempty"`
	KeyPairName             string              `json:"keyPairName"`
	PrivatePoolOptions      *PrivatePoolOptions `json:"privatePoolOptions,omitempty"`
}

// PrivatePoolOptions describes the private pool (capacity reservation) settings for Alicloud.
type PrivatePoolOptions struct {
	// MatchCriteria is the type of the private pool to use. Valid values are "Open", "Target" and "None".
	MatchCriteria string `json:"matchCriteria,omitempty"`
	// ID is the ID of the private pool. It is required when MatchCriteria is "Target".
	ID string `json:"id,omitempty"`
}

// AlicloudDataDisk describes DataDisk for Alicloud.
type AlicloudDataDisk struct {
	Name               string `json:"name,omitempty"`
	Category           string `json:"category,omitempty"`
	Description        string `json:"description,omitempty"`
	Encrypted          bool   `json:"encrypted,omitempty"`
	DeleteWithInstance *bool  `json:"deleteWithInstance,omitempty"`
	Size               int    `json:"size,omitempty"`
}

// AlicloudSystemDisk describes SystemDisk for Alicloud.
type AlicloudSystemDisk struct {
	Category string `json:"category,omitempty"`
	Size     int    `json:"size"`
}
