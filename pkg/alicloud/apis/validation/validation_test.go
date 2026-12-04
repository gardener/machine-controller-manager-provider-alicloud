// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package validation

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"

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
				Entry("keyPairName", func(s *api.ProviderSpec) { s.KeyPairName = "" }, "keyPairName"),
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

		It("should fail when spec is nil", func() {
			errs := ValidateProviderSpecNSecret(nil, validSecret())
			Expect(errs).NotTo(BeEmpty())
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
