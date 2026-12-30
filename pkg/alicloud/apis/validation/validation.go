// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

// Package validation - validation is used to validate cloud specific ProviderSpec
package validation

import (
	"fmt"
	"regexp"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"

	api "github.com/gardener/machine-controller-manager-provider-alicloud/pkg/alicloud/apis"
)

const (
	accessKeyIDKey        = "alicloudAccessKeyID"
	altAccessKeyIDKey     = "accessKeyID"
	accessKeySecretKey    = "alicloudAccessKeySecret"
	altAccessKeySecretKey = "accessKeySecret"
	userDataKey           = "userData"

	clusterTagPrefix = "kubernetes.io/cluster/"
	roleTagPrefix    = "kubernetes.io/role/"

	privatePoolMatchCriteriaOpen   = "Open"
	privatePoolMatchCriteriaTarget = "Target"
	privatePoolMatchCriteriaNone   = "None"
)

// ValidateProviderSpecNSecret validates provider spec and secret to check if all fields are present and valid
func ValidateProviderSpecNSecret(spec *api.ProviderSpec, secret *corev1.Secret) []error {
	var allErrs []error
	allErrs = append(allErrs, validateProviderSpec(spec)...)
	allErrs = append(allErrs, validateSecret(secret)...)
	return allErrs
}

func validateProviderSpec(spec *api.ProviderSpec) []error {
	var allErrs []error

	if spec == nil {
		return append(allErrs, fmt.Errorf("providerSpec is required"))
	}

	fldPath := field.NewPath("providerSpec")

	// Required fields
	if spec.ImageID == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("imageID"), "imageID is required"))
	} else if !isPrintableASCII(spec.ImageID) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("imageID"), spec.ImageID, "must contain only printable characters"))
	}

	if spec.InstanceType == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("instanceType"), "instanceType is required"))
	} else if !isPrintableASCII(spec.InstanceType) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("instanceType"), spec.InstanceType, "must contain only printable characters"))
	}

	if spec.Region == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("region"), "region is required"))
	} else if !isPrintableASCII(spec.Region) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("region"), spec.Region, "must contain only printable characters"))
	}

	if spec.VSwitchID == "" {
		allErrs = append(allErrs, field.Required(fldPath.Child("vSwitchID"), "vSwitchID is required"))
	} else if !isPrintableASCII(spec.VSwitchID) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("vSwitchID"), spec.VSwitchID, "must contain only printable characters"))
	}

	// Optional string fields: only charset-checked when non-empty
	if spec.KeyPairName != "" && !isPrintableASCII(spec.KeyPairName) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("keyPairName"), spec.KeyPairName, "must contain only printable characters"))
	}
	if spec.ZoneID != "" && !isPrintableASCII(spec.ZoneID) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("zoneID"), spec.ZoneID, "must contain only printable characters"))
	}
	if spec.SecurityGroupID != "" && !isPrintableASCII(spec.SecurityGroupID) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("securityGroupID"), spec.SecurityGroupID, "must contain only printable characters"))
	}
	if spec.InstanceChargeType != "" && !isPrintableASCII(spec.InstanceChargeType) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("instanceChargeType"), spec.InstanceChargeType, "must contain only printable characters"))
	}
	if spec.InternetChargeType != "" && !isPrintableASCII(spec.InternetChargeType) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("internetChargeType"), spec.InternetChargeType, "must contain only printable characters"))
	}
	if spec.SpotStrategy != "" && !isPrintableASCII(spec.SpotStrategy) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("spotStrategy"), spec.SpotStrategy, "must contain only printable characters"))
	}
	if spec.IoOptimized != "" && !isPrintableASCII(spec.IoOptimized) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("IoOptimized"), spec.IoOptimized, "must contain only printable characters"))
	}
	if spec.PrivateIPAddress != "" && !isPrintableASCII(spec.PrivateIPAddress) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("privateIPAddress"), spec.PrivateIPAddress, "must contain only printable characters"))
	}
	allErrs = append(allErrs, validateSystemDisk(spec.SystemDisk, fldPath.Child("systemDisk"))...)

	allErrs = append(allErrs, validateDataDisks(spec.DataDisks, fldPath.Child("dataDisks"))...)

	// Bandwidth limits per Alicloud RunInstances API (ecs-20140526 SDK v7.7.4):
	// https://github.com/alibabacloud-go/ecs-20140526/blob/v7.7.4/client/run_instances_request_model.go#L482-L499
	if in := spec.InternetMaxBandwidthIn; in != nil {
		// Per Alicloud API: 1..10 when outbound <= 10, otherwise 1..outbound
		maxIn := 10
		if out := spec.InternetMaxBandwidthOut; out != nil && *out > 10 {
			maxIn = min(*out, 100)
		}
		if *in < 1 || *in > maxIn {
			allErrs = append(allErrs, field.Invalid(fldPath.Child("internetMaxBandwidthIn"), *in, fmt.Sprintf("must be between 1 and %d", maxIn)))
		}
	}
	if spec.InternetMaxBandwidthOut != nil && (*spec.InternetMaxBandwidthOut < 0 || *spec.InternetMaxBandwidthOut > 100) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("internetMaxBandwidthOut"), *spec.InternetMaxBandwidthOut, "must be between 0 and 100, inclusive"))
	}

	// Tags: cluster and role prefixes must each be present at least once
	allErrs = append(allErrs, validateTags(spec.Tags, fldPath.Child("tags"))...)

	allErrs = append(allErrs, validatePrivatePoolOptions(spec.PrivatePoolOptions, fldPath.Child("privatePoolOptions"))...)

	return allErrs
}

func validateDataDisks(dataDisks []api.AlicloudDataDisk, fldPath *field.Path) []error {
	var allErrs []error

	for i, dataDisk := range dataDisks {
		if dataDisk.Size <= 0 {
			allErrs = append(allErrs, field.Invalid(fldPath.Index(i).Child("size"), dataDisk.Size, "must be greater than 0"))
		}
		if dataDisk.Name != "" && !isPrintableASCII(dataDisk.Name) {
			allErrs = append(allErrs, field.Invalid(fldPath.Index(i).Child("name"), dataDisk.Name, "must contain only printable characters"))
		}
		if dataDisk.Category != "" && !isPrintableASCII(dataDisk.Category) {
			allErrs = append(allErrs, field.Invalid(fldPath.Index(i).Child("category"), dataDisk.Category, "must contain only printable characters"))
		}
	}

	return allErrs
}

func validateSystemDisk(systemDisk *api.AlicloudSystemDisk, fldPath *field.Path) []error {
	if systemDisk == nil {
		return nil
	}

	var allErrs []error

	if systemDisk.Size <= 0 {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("size"), systemDisk.Size, "must be greater than 0"))
	}

	// Category is optional: when empty it is not sent and Alicloud applies its default
	if systemDisk.Category != "" && !isPrintableASCII(systemDisk.Category) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("category"), systemDisk.Category, "must contain only printable characters"))
	}

	return allErrs
}

func validateTags(tags map[string]string, fldPath *field.Path) []error {
	var allErrs []error
	var clusterTagFound, roleTagFound bool

	for key, value := range tags {
		if !isPrintableASCII(key) {
			allErrs = append(allErrs, field.Invalid(fldPath, key, "tag key must contain only printable characters"))
		}
		if !isPrintableASCII(value) {
			allErrs = append(allErrs, field.Invalid(fldPath, value, "tag value must contain only printable characters"))
		}
		if strings.HasPrefix(key, clusterTagPrefix) {
			clusterTagFound = true
		}
		if strings.HasPrefix(key, roleTagPrefix) {
			roleTagFound = true
		}
	}

	if !clusterTagFound {
		allErrs = append(allErrs, field.Required(fldPath, fmt.Sprintf("tags must contain a key with prefix %q", clusterTagPrefix)))
	}
	if !roleTagFound {
		allErrs = append(allErrs, field.Required(fldPath, fmt.Sprintf("tags must contain a key with prefix %q", roleTagPrefix)))
	}

	return allErrs
}

func validateSecret(secret *corev1.Secret) []error {
	var allErrs []error

	if secret == nil {
		return append(allErrs, fmt.Errorf("secret is required"))
	}

	fldPath := field.NewPath("secret")

	if isEmptySecretData(secret.Data, accessKeyIDKey, altAccessKeyIDKey) {
		allErrs = append(allErrs, field.Required(fldPath.Child(accessKeyIDKey), fmt.Sprintf("%s or %s is required", accessKeyIDKey, altAccessKeyIDKey)))
	}
	if isEmptySecretData(secret.Data, accessKeySecretKey, altAccessKeySecretKey) {
		allErrs = append(allErrs, field.Required(fldPath.Child(accessKeySecretKey), fmt.Sprintf("%s or %s is required", accessKeySecretKey, altAccessKeySecretKey)))
	}
	if len(secret.Data[userDataKey]) == 0 {
		allErrs = append(allErrs, field.Required(fldPath.Child(userDataKey), "userData is required"))
	}

	return allErrs
}

func isEmptySecretData(data map[string][]byte, keys ...string) bool {
	for _, k := range keys {
		if len(data[k]) > 0 {
			return false
		}
	}
	return true
}

var printableASCII = regexp.MustCompile(`^[[:print:]]*$`)

func isPrintableASCII(s string) bool {
	return printableASCII.MatchString(s)
}

func validatePrivatePoolOptions(options *api.PrivatePoolOptions, fldPath *field.Path) []error {
	if options == nil {
		return nil
	}

	var allErrs []error

	switch options.MatchCriteria {
	case "":
		allErrs = append(allErrs, field.Required(fldPath.Child("matchCriteria"), "matchCriteria is required if privatePoolOptions is defined"))
	case privatePoolMatchCriteriaTarget:
		if options.ID == "" {
			allErrs = append(allErrs, field.Required(fldPath.Child("id"), fmt.Sprintf("id is required when matchCriteria is %q", privatePoolMatchCriteriaTarget)))
		}
	case privatePoolMatchCriteriaOpen: // id is optional for Open
	case privatePoolMatchCriteriaNone:
		if options.ID != "" {
			allErrs = append(allErrs, field.Invalid(fldPath.Child("id"), options.ID, fmt.Sprintf("id must be empty when matchCriteria is %q", privatePoolMatchCriteriaNone)))
		}
	default:
		allErrs = append(allErrs, field.NotSupported(fldPath.Child("matchCriteria"), options.MatchCriteria, []string{privatePoolMatchCriteriaOpen, privatePoolMatchCriteriaTarget, privatePoolMatchCriteriaNone}))
	}

	if options.ID != "" && !isPrintableASCII(options.ID) {
		allErrs = append(allErrs, field.Invalid(fldPath.Child("id"), options.ID, "must contain only printable characters"))
	}

	return allErrs
}
