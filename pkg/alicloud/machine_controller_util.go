// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package alicloud

import (
	"encoding/json"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	utilerrors "k8s.io/apimachinery/pkg/util/errors"

	api "github.com/gardener/machine-controller-manager-provider-alicloud/pkg/alicloud/apis"
	"github.com/gardener/machine-controller-manager-provider-alicloud/pkg/alicloud/apis/validation"
	"github.com/gardener/machine-controller-manager/pkg/apis/machine/v1alpha1"
	"github.com/gardener/machine-controller-manager/pkg/util/provider/machinecodes/codes"
	"github.com/gardener/machine-controller-manager/pkg/util/provider/machinecodes/status"
)

const (
	// ProviderAlicloud string const to identify Alicloud provider
	ProviderAlicloud = "Alicloud"
)

func decodeProviderSpec(machineClass *v1alpha1.MachineClass, secret *corev1.Secret) (*api.ProviderSpec, error) {
	var providerSpec *api.ProviderSpec
	if err := json.Unmarshal(machineClass.ProviderSpec.Raw, &providerSpec); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	if errs := validation.ValidateProviderSpecNSecret(providerSpec, secret); len(errs) > 0 {
		return nil, status.Error(codes.InvalidArgument, utilerrors.NewAggregate(errs).Error())
	}

	return providerSpec, nil
}

func encodeProviderID(region, instanceID string) string {
	return fmt.Sprintf("%s.%s", region, instanceID)
}

func decodeProviderID(providerID string) string {
	splitProviderID := strings.Split(providerID, ".")
	return splitProviderID[len(splitProviderID)-1]
}

// Host name in Alicloud has relationship with Instance ID
// i-uf69zddmom11ci7est12 => izuf69zddmom11ci7est12z
func instanceIDToName(instanceID string) string {
	return strings.Replace(instanceID, "-", "z", 1) + "z"
}
