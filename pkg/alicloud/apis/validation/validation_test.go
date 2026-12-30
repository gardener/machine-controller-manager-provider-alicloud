// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/utils/ptr"

	api "github.com/gardener/machine-controller-manager-provider-alicloud/pkg/alicloud/apis"
)

var _ = Describe("ValidateProviderSpecNSecret", func() {
	var (
		validSpec   func() *api.ProviderSpec
		validSecret func() *corev1.Secret
	)

	validSpec = func() *api.ProviderSpec {
		return &api.ProviderSpec{
			ImageID:      "ubuntu_20_04_x64_20G_alibase_20210420.vhd",
			InstanceType: "ecs.c6.large",
			Region:       "cn-hangzhou",
			VSwitchID:    "vsw-bp1s5fnvk4gn2tws03ziX",
			KeyPairName:  "my-keypair",
			Tags: map[string]string{
				"kubernetes.io/cluster/shoot--test--foo": "1",
				"kubernetes.io/role/node":                "1",
			},
		}
	}

	validSecret = func() *corev1.Secret {
		return &corev1.Secret{
			Data: map[string][]byte{
				accessKeyIDKey:     []byte("LTAI5tABCDEF"),
				accessKeySecretKey: []byte("secret123"),
				userDataKey:        []byte("#!/bin/bash\necho ok"),
			},
		}
	}

	Describe("providerSpec validation", func() {
		Context("required fields", func() {
			It("should pass with a valid spec", func() {
				Expect(ValidateProviderSpecNSecret(validSpec(), validSecret())).To(BeEmpty())
			})

			DescribeTable("should fail when a required field is empty",
				func(mutate func(*api.ProviderSpec), fieldName string) {
					spec := validSpec()
					mutate(spec)
					errs := ValidateProviderSpecNSecret(spec, validSecret())
					Expect(errs).NotTo(BeEmpty())
					Expect(errs[0].Error()).To(ContainSubstring(fieldName))
				},
				Entry("imageID", func(s *api.ProviderSpec) { s.ImageID = "" }, "imageID"),
				Entry("instanceType", func(s *api.ProviderSpec) { s.InstanceType = "" }, "instanceType"),
				Entry("region", func(s *api.ProviderSpec) { s.Region = "" }, "region"),
				Entry("vSwitchID", func(s *api.ProviderSpec) { s.VSwitchID = "" }, "vSwitchID"),
			)
		})

		Context("charset validation", func() {
			const control = "bad\nvalue"

			DescribeTable("should reject control characters in required fields",
				func(mutate func(*api.ProviderSpec), fieldName string) {
					spec := validSpec()
					mutate(spec)
					errs := ValidateProviderSpecNSecret(spec, validSecret())
					Expect(errs).NotTo(BeEmpty())
					Expect(errs[0].Error()).To(ContainSubstring(fieldName))
				},
				Entry("imageID", func(s *api.ProviderSpec) { s.ImageID = control }, "imageID"),
				Entry("instanceType", func(s *api.ProviderSpec) { s.InstanceType = control }, "instanceType"),
				Entry("region", func(s *api.ProviderSpec) { s.Region = control }, "region"),
				Entry("vSwitchID", func(s *api.ProviderSpec) { s.VSwitchID = control }, "vSwitchID"),
				Entry("keyPairName", func(s *api.ProviderSpec) { s.KeyPairName = control }, "keyPairName"),
			)

			DescribeTable("should reject control characters in optional fields when non-empty",
				func(mutate func(*api.ProviderSpec), fieldName string) {
					spec := validSpec()
					mutate(spec)
					errs := ValidateProviderSpecNSecret(spec, validSecret())
					Expect(errs).NotTo(BeEmpty())
					Expect(errs[0].Error()).To(ContainSubstring(fieldName))
				},
				Entry("zoneID", func(s *api.ProviderSpec) { s.ZoneID = control }, "zoneID"),
				Entry("securityGroupID", func(s *api.ProviderSpec) { s.SecurityGroupID = control }, "securityGroupID"),
				Entry("instanceChargeType", func(s *api.ProviderSpec) { s.InstanceChargeType = control }, "instanceChargeType"),
				Entry("internetChargeType", func(s *api.ProviderSpec) { s.InternetChargeType = control }, "internetChargeType"),
				Entry("spotStrategy", func(s *api.ProviderSpec) { s.SpotStrategy = control }, "spotStrategy"),
				Entry("IoOptimized", func(s *api.ProviderSpec) { s.IoOptimized = control }, "IoOptimized"),
				Entry("privateIPAddress", func(s *api.ProviderSpec) { s.PrivateIPAddress = control }, "privateIPAddress"),
			)
		})

		Context("tags validation", func() {
			It("should fail when cluster tag prefix is absent", func() {
				spec := validSpec()
				delete(spec.Tags, "kubernetes.io/cluster/shoot--test--foo")
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring(clusterTagPrefix))
			})

			It("should fail when role tag prefix is absent", func() {
				spec := validSpec()
				delete(spec.Tags, "kubernetes.io/role/node")
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring(roleTagPrefix))
			})

			It("should reject control characters in tag keys", func() {
				spec := validSpec()
				spec.Tags["bad\nkey"] = "val"
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
			})

			It("should reject control characters in tag values", func() {
				spec := validSpec()
				spec.Tags["my-key"] = "bad\nvalue"
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
			})
		})

		Context("systemDisk validation", func() {
			It("should pass when systemDisk is not set", func() {
				spec := validSpec()
				spec.SystemDisk = nil
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass with a valid systemDisk", func() {
				spec := validSpec()
				spec.SystemDisk = &api.AlicloudSystemDisk{Category: "cloud_essd", Size: 50}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass when category is empty, since Alicloud applies a default", func() {
				spec := validSpec()
				spec.SystemDisk = &api.AlicloudSystemDisk{Size: 50}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			DescribeTable("should fail for an invalid systemDisk field",
				func(disk api.AlicloudSystemDisk, expectedErr error) {
					spec := validSpec()
					spec.SystemDisk = &disk
					errs := ValidateProviderSpecNSecret(spec, validSecret())
					Expect(errs).To(HaveLen(1))
					Expect(errs[0]).To(Equal(expectedErr))
				},
				Entry("zero size", api.AlicloudSystemDisk{Category: "cloud_essd", Size: 0},
					field.Invalid(field.NewPath("providerSpec").Child("systemDisk").Child("size"), 0, "must be greater than 0")),
				Entry("negative size", api.AlicloudSystemDisk{Category: "cloud_essd", Size: -10},
					field.Invalid(field.NewPath("providerSpec").Child("systemDisk").Child("size"), -10, "must be greater than 0")),
				Entry("control characters in category", api.AlicloudSystemDisk{Category: "bad\nvalue", Size: 50},
					field.Invalid(field.NewPath("providerSpec").Child("systemDisk").Child("category"), "bad\nvalue", "must contain only printable characters")),
			)

			It("should report both size and category errors together", func() {
				spec := validSpec()
				spec.SystemDisk = &api.AlicloudSystemDisk{Category: "bad\nvalue", Size: 0}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).To(HaveLen(2))
				Expect(errs[0]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("systemDisk").Child("size"), 0, "must be greater than 0")))
				Expect(errs[1]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("systemDisk").Child("category"), "bad\nvalue", "must contain only printable characters")))
			})
		})

		Context("dataDisks validation", func() {
			It("should pass when dataDisks are not set", func() {
				spec := validSpec()
				spec.DataDisks = nil
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass with valid dataDisks", func() {
				spec := validSpec()
				spec.DataDisks = []api.AlicloudDataDisk{
					{Name: "disk-1", Category: "cloud_essd", Size: 50},
					{Name: "disk-2", Size: 100},
				}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass when name and category are empty", func() {
				spec := validSpec()
				spec.DataDisks = []api.AlicloudDataDisk{{Size: 50}}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			DescribeTable("should fail for an invalid dataDisk field",
				func(disk api.AlicloudDataDisk, expectedErr error) {
					spec := validSpec()
					spec.DataDisks = []api.AlicloudDataDisk{disk}
					errs := ValidateProviderSpecNSecret(spec, validSecret())
					Expect(errs).To(HaveLen(1))
					Expect(errs[0]).To(Equal(expectedErr))
				},
				Entry("zero size", api.AlicloudDataDisk{Name: "disk-1", Size: 0},
					field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(0).Child("size"), 0, "must be greater than 0")),
				Entry("negative size", api.AlicloudDataDisk{Name: "disk-1", Size: -5},
					field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(0).Child("size"), -5, "must be greater than 0")),
				Entry("control characters in name", api.AlicloudDataDisk{Name: "bad\nname", Size: 50},
					field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(0).Child("name"), "bad\nname", "must contain only printable characters")),
				Entry("control characters in category", api.AlicloudDataDisk{Name: "disk-1", Category: "bad\nvalue", Size: 50},
					field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(0).Child("category"), "bad\nvalue", "must contain only printable characters")),
			)

			It("should report the index of the invalid disk", func() {
				spec := validSpec()
				spec.DataDisks = []api.AlicloudDataDisk{
					{Name: "disk-1", Size: 50},
					{Name: "disk-2", Size: 0},
				}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).To(HaveLen(1))
				Expect(errs[0]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(1).Child("size"), 0, "must be greater than 0")))
			})

			It("should report all errors across multiple disks", func() {
				spec := validSpec()
				spec.DataDisks = []api.AlicloudDataDisk{
					{Name: "bad\nname", Size: 0},
					{Name: "disk-2", Category: "bad\nvalue", Size: 50},
				}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).To(HaveLen(3))
				Expect(errs[0]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(0).Child("size"), 0, "must be greater than 0")))
				Expect(errs[1]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(0).Child("name"), "bad\nname", "must contain only printable characters")))
				Expect(errs[2]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("dataDisks").Index(1).Child("category"), "bad\nvalue", "must contain only printable characters")))
			})
		})

		Context("internet bandwidth validation", func() {
			DescribeTable("should pass for valid bandwidth values",
				func(in, out *int) {
					spec := validSpec()
					spec.InternetMaxBandwidthIn = in
					spec.InternetMaxBandwidthOut = out
					Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
				},
				Entry("both unset", nil, nil),
				Entry("out at lower bound, in unset", nil, ptr.To(0)),
				Entry("out at upper bound, in unset", nil, ptr.To(100)),
				Entry("in at lower bound, out unset", ptr.To(1), nil),
				Entry("in at 10, out unset", ptr.To(10), nil),
				Entry("in at 10, out below 10", ptr.To(10), ptr.To(5)),
				Entry("in equals out, out above 10", ptr.To(50), ptr.To(50)),
				Entry("in and out at 100", ptr.To(100), ptr.To(100)),
			)

			DescribeTable("should fail for invalid bandwidth values",
				func(in, out *int, expectedErr error) {
					spec := validSpec()
					spec.InternetMaxBandwidthIn = in
					spec.InternetMaxBandwidthOut = out
					errs := ValidateProviderSpecNSecret(spec, validSecret())
					Expect(errs).To(HaveLen(1))
					Expect(errs[0]).To(Equal(expectedErr))
				},
				Entry("in below 1", ptr.To(0), nil,
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthIn"), 0, "must be between 1 and 10")),
				Entry("in negative", ptr.To(-1), nil,
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthIn"), -1, "must be between 1 and 10")),
				Entry("in above 10, out unset", ptr.To(11), nil,
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthIn"), 11, "must be between 1 and 10")),
				Entry("in above 10, out exactly 10", ptr.To(11), ptr.To(10),
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthIn"), 11, "must be between 1 and 10")),
				Entry("in above out, out above 10", ptr.To(51), ptr.To(50),
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthIn"), 51, "must be between 1 and 50")),
				Entry("out negative", nil, ptr.To(-1),
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthOut"), -1, "must be between 0 and 100, inclusive")),
				Entry("out above 100", nil, ptr.To(101),
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthOut"), 101, "must be between 0 and 100, inclusive")),
				Entry("out above 100, in within cap", ptr.To(100), ptr.To(500),
					field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthOut"), 500, "must be between 0 and 100, inclusive")),
			)

			It("should report both errors when out is above 100 and in is above the cap", func() {
				spec := validSpec()
				spec.InternetMaxBandwidthIn = ptr.To(101)
				spec.InternetMaxBandwidthOut = ptr.To(500)
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).To(HaveLen(2))
				Expect(errs[0]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthIn"), 101, "must be between 1 and 100")))
				Expect(errs[1]).To(Equal(field.Invalid(field.NewPath("providerSpec").Child("internetMaxBandwidthOut"), 500, "must be between 0 and 100, inclusive")))
			})
		})

		It("should fail when spec is nil", func() {
			errs := ValidateProviderSpecNSecret(nil, validSecret())
			Expect(errs).NotTo(BeEmpty())
		})

		Context("privatePoolOptions validation", func() {
			It("should pass when privatePoolOptions is not set", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = nil
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass with matchCriteria Open and no id", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "Open"}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass with matchCriteria None and no id", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "None"}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass with matchCriteria Target and an id", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "Target", ID: "eap-bp67acfmxazb4"}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should pass with matchCriteria Open and an id", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "Open", ID: "eap-bp67acfmxazb4"}
				Expect(ValidateProviderSpecNSecret(spec, validSecret())).To(BeEmpty())
			})

			It("should fail with matchCriteria Target and no id", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "Target"}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring("privatePoolOptions.id"))
			})

			It("should fail with an unsupported matchCriteria", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "Invalid"}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring("privatePoolOptions.matchCriteria"))
			})

			It("should fail when privatePoolOptions is set but matchCriteria is empty", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring("privatePoolOptions.matchCriteria"))
			})

			It("should fail when id contains non-printable characters", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "Target", ID: "eap-bp67\x00acfmxazb4"}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring("privatePoolOptions.id"))
			})

			It("should fail with matchCriteria None and an id", func() {
				spec := validSpec()
				spec.PrivatePoolOptions = &api.PrivatePoolOptions{MatchCriteria: "None", ID: "eap-bp67acfmxazb4"}
				errs := ValidateProviderSpecNSecret(spec, validSecret())
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring("privatePoolOptions.id"))
			})
		})
	})

	Describe("secret validation", func() {
		It("should fail when secret is nil", func() {
			errs := ValidateProviderSpecNSecret(validSpec(), nil)
			Expect(errs).NotTo(BeEmpty())
		})

		It("should accept alternative accessKeyID key", func() {
			secret := validSecret()
			delete(secret.Data, accessKeyIDKey)
			secret.Data[altAccessKeyIDKey] = []byte("LTAI5tABCDEF")
			Expect(ValidateProviderSpecNSecret(validSpec(), secret)).To(BeEmpty())
		})

		It("should accept alternative accessKeySecret key", func() {
			secret := validSecret()
			delete(secret.Data, accessKeySecretKey)
			secret.Data[altAccessKeySecretKey] = []byte("secret123")
			Expect(ValidateProviderSpecNSecret(validSpec(), secret)).To(BeEmpty())
		})

		DescribeTable("should fail when a required secret key is absent",
			func(deleteKey string, errorSubstring string) {
				secret := validSecret()
				delete(secret.Data, deleteKey)
				errs := ValidateProviderSpecNSecret(validSpec(), secret)
				Expect(errs).NotTo(BeEmpty())
				Expect(errs[0].Error()).To(ContainSubstring(errorSubstring))
			},
			Entry("accessKeyID", accessKeyIDKey, accessKeyIDKey),
			Entry("accessKeySecret", accessKeySecretKey, accessKeySecretKey),
			Entry("userData", userDataKey, userDataKey),
		)
	})
})
