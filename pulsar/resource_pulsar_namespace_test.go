// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package pulsar

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/apache/pulsar-client-go/pulsaradmin/pkg/admin"
	"github.com/apache/pulsar-client-go/pulsaradmin/pkg/utils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func init() {
	initTestWebServiceURL()

	resource.AddTestSweepers("pulsar_namespace", &resource.Sweeper{
		Name: "pulsar_namespace",
		F:    testSweepNS,
		Dependencies: []string{
			"pulsar_cluster",
			"pulsar_tenant",
		},
	})
}

func testSweepNS(url string) error {

	client, err := sharedClient(url)
	if err != nil {
		return fmt.Errorf("ERROR_GETTING_PULSAR_CLIENT: %w", err)
	}

	conn := client.(admin.Client)

	tenants, err := conn.Tenants().List()
	if err != nil {
		return fmt.Errorf("ERROR_GETTING_TENANTS: %w", err)
	}

	for _, t := range tenants {
		nsList, err := conn.Namespaces().GetNamespaces(t)
		if err != nil {
			return fmt.Errorf("ERROR_GETTING_NAMESPACE_LIST: %w", err)
		}

		for _, ns := range nsList {
			return conn.Namespaces().DeleteNamespace(ns)
		}
	}

	return nil
}

func TestNamespace(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "bundles", "1"),
				),
			},
			{
				Config:             testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestNamespaceBundles(t *testing.T) {
	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceBundles(testWebServiceURL, cName, tName, nsName, 3),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "bundles", "3"),
					testNamespaceBundleCount(tName+"/"+nsName, 3),
				),
			},
			{
				Config: testPulsarNamespaceBundles(testWebServiceURL, cName, tName, nsName, 6),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "bundles", "6"),
					testNamespaceBundleCount(tName+"/"+nsName, 6),
				),
			},
		},
	})
}

func TestNamespaceWithUpdate(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "dispatch_rate.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "subscription_dispatch_rate.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "retention_policies.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "namespace_config.#", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "enable_deduplication"),
					resource.TestCheckNoResourceAttr(resourceName, "permission_grant.#"),
				),
			},
			{
				Config: testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "dispatch_rate.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "subscription_dispatch_rate.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "retention_policies.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "namespace_config.#", "1"),
					resource.TestCheckResourceAttr(
						resourceName,
						"namespace_config.0.schema_auto_update_compatibility_strategy",
						"ForwardTransitive",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"namespace_config.0.schema_compatibility_strategy",
						"BackwardTransitive",
					),
					resource.TestCheckResourceAttr(resourceName, "enable_deduplication", "true"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.role", "some-role-1"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.0", "consume"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.1", "functions"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.2", "produce"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.role", "some-role-2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.actions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.actions.0", "consume"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.actions.1", "produce"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.enable", "true"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.type", "partitioned"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.partitions", "3"),
				),
			},
			{
				Config:             testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestNamespaceWithUndefinedOptionalsUpdate(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "dispatch_rate.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "subscription_dispatch_rate.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "retention_policies.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "backlog_quota.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "namespace_config.#", "0"),
					resource.TestCheckNoResourceAttr(resourceName, "enable_deduplication"),
					resource.TestCheckNoResourceAttr(resourceName, "permission_grant.#"),
				),
			},
			{
				Config: testPulsarNamespaceWithUndefinedOptionalsInNsConf(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "dispatch_rate.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "subscription_dispatch_rate.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "retention_policies.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "backlog_quota.#", "0"),
					resource.TestCheckResourceAttr(resourceName, "namespace_config.#", "1"),
					resource.TestCheckResourceAttr(
						resourceName,
						"namespace_config.0.schema_auto_update_compatibility_strategy",
						"",
					),
					resource.TestCheckResourceAttr(
						resourceName,
						"namespace_config.0.schema_compatibility_strategy",
						"",
					),
					resource.TestCheckNoResourceAttr(resourceName, "enable_deduplication"),
					resource.TestCheckNoResourceAttr(resourceName, "permission_grant.#"),
				),
			},
			{
				Config:             testPulsarNamespaceWithUndefinedOptionalsInNsConf(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestNamespaceWithPermissionGrantUpdate(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "permission_grant.#"),
				),
			},
			{
				Config: testPulsarNamespaceWithPermissionGrants(testWebServiceURL, cName, tName, nsName,
					`permission_grant {
						role 		= "some-role-1"
						actions = ["produce", "consume", "functions"]
					}

					permission_grant {
						role 		= "some-role-2"
						actions = ["produce", "consume"]
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.role", "some-role-1"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.#", "3"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.0", "consume"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.1", "functions"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.2", "produce"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.role", "some-role-2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.actions.#", "2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.actions.0", "consume"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.1.actions.1", "produce"),
				),
			},
			{
				Config: testPulsarNamespaceWithPermissionGrants(testWebServiceURL, cName, tName, nsName,
					`permission_grant {
						role 		= "some-role-2"
						actions = ["produce"]
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.role", "some-role-2"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.0", "produce"),
				),
			},
		},
	})
}

func TestNamespaceWithTopicAutoCreationUpdate(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "topic_auto_creation.#"),
				),
			},
			{
				Config: testPulsarNamespaceWithTopicAutoCreation(testWebServiceURL, cName, tName, nsName,
					`topic_auto_creation {
						enable = "false"
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.enable", "false"),
				),
			},
			{
				Config: testPulsarNamespaceWithTopicAutoCreation(testWebServiceURL, cName, tName, nsName,
					`topic_auto_creation {
						enable = "true"
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.enable", "true"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.type", "non-partitioned"),
				),
			},
			{
				Config: testPulsarNamespaceWithTopicAutoCreation(testWebServiceURL, cName, tName, nsName,
					`topic_auto_creation {
						enable = "true"
						type = "partitioned"
						partitions = 3
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.enable", "true"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.type", "partitioned"),
					resource.TestCheckResourceAttr(resourceName, "topic_auto_creation.0.partitions", "3"),
				),
			},
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "topic_auto_creation.#"),
				),
			},
		},
	})
}

func TestNamespaceWithInactiveTopicUpdate(t *testing.T) {
	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)
	namespace := fmt.Sprintf("%s/%s", tName, nsName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "inactive_topic.#"),
					testNamespaceInactiveTopicPolicy(namespace, false, false, 0, ""),
				),
			},
			{
				Config: testPulsarNamespaceWithInactiveTopic(testWebServiceURL, cName, tName, nsName,
					`inactive_topic {
						enable_delete_while_inactive = true
						max_inactive_duration = "60s"
						delete_mode = "delete_when_no_subscriptions"
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.0.enable_delete_while_inactive", "true"),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.0.max_inactive_duration", "60s"),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.0.delete_mode", "delete_when_no_subscriptions"),
					testNamespaceInactiveTopicPolicy(namespace, true, true, 60, "delete_when_no_subscriptions"),
				),
			},
			{
				Config: testPulsarNamespaceWithInactiveTopic(testWebServiceURL, cName, tName, nsName,
					`inactive_topic {
						enable_delete_while_inactive = false
						max_inactive_duration = "120s"
						delete_mode = "delete_when_subscriptions_caught_up"
					}`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.0.enable_delete_while_inactive", "false"),
					resource.TestCheckResourceAttr(resourceName, "inactive_topic.0.max_inactive_duration", "120s"),
					resource.TestCheckResourceAttr(
						resourceName,
						"inactive_topic.0.delete_mode",
						"delete_when_subscriptions_caught_up",
					),
					testNamespaceInactiveTopicPolicy(namespace, true, false, 120, "delete_when_subscriptions_caught_up"),
				),
			},
			{
				Config: testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					resource.TestCheckNoResourceAttr(resourceName, "inactive_topic.#"),
					testNamespaceInactiveTopicPolicy(namespace, false, false, 0, ""),
				),
			},
			{
				Config:             testPulsarNamespaceWithoutOptionals(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestNamespaceWithInvalidInactiveTopicDeleteMode(t *testing.T) {
	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithInactiveTopic(testWebServiceURL, cName, tName, nsName,
					`inactive_topic {
						enable_delete_while_inactive = true
						max_inactive_duration = "60s"
						delete_mode = "invalid_mode"
					}`),
				ExpectError: regexp.MustCompile(
					`must be one of delete_when_no_subscriptions or delete_when_subscriptions_caught_up`,
				),
			},
		},
	})
}

// A namespace that is created in Pulsar but whose config step is then rejected
// by the broker must stay in state, otherwise the next apply fails because the
// namespace already exists.
func TestNamespaceConfigFailureAfterCreateKeepsNamespaceInState(t *testing.T) {
	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config:      testPulsarNamespaceWithRejectedPersistence(testWebServiceURL, cName, tName, nsName),
				ExpectError: regexp.MustCompile(`ERROR_CREATE_NAMESPACE_CONFIG`),
			},
			{
				RefreshState: true,
				// The failed resource is tainted, so the next plan replaces it.
				ExpectNonEmptyPlan: true,
				Check:              testPulsarNamespaceExists(resourceName),
			},
		},
	})
}

// The ack quorum is larger than the write quorum, which the broker rejects
// only after the namespace itself has been created.
func testPulsarNamespaceWithRejectedPersistence(wsURL, cluster, tenant, ns string) string {
	return testPulsarNamespaceBase(wsURL, cluster, tenant) + fmt.Sprintf(`
resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = %q

  persistence_policies {
    bookkeeper_ensemble                 = 1
    bookkeeper_write_quorum             = 1
    bookkeeper_ack_quorum               = 2
    managed_ledger_max_mark_delete_rate = 0.0
  }
}
`, ns)
}

func TestNamespaceWithInvalidInactiveTopicDuration(t *testing.T) {
	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithInactiveTopic(testWebServiceURL, cName, tName, nsName,
					`inactive_topic {
						enable_delete_while_inactive = true
						max_inactive_duration = "60m"
						delete_mode = "delete_when_no_subscriptions"
					}`),
				ExpectError: regexp.MustCompile(`must use seconds format like 60s`),
			},
		},
	})
}

func TestImportExistingNamespace(t *testing.T) {
	tname := "public"
	ns := acctest.RandString(10)

	id := tname + "/" + ns

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			createNamespace(t, id)
			t.Cleanup(func() {
				if err := getClientFromMeta(testAccProvider.Meta()).Namespaces().DeleteNamespace(id); err != nil {
					t.Fatalf("ERROR_DELETING_TEST_NS: %v", err)
				}
			})
		},
		CheckDestroy:      testPulsarNamespaceDestroy,
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				ResourceName:     "pulsar_namespace.test",
				ImportState:      true,
				Config:           testPulsarExistingNamespaceWithoutOptionals(testWebServiceURL, ns),
				ImportStateId:    id,
				ImportStateCheck: testNamespaceImported(),
			},
		},
	})
}

func TestImportMissingNamespaceFails(t *testing.T) {
	ns := fmt.Sprintf("missing-%s", acctest.RandString(5))
	id := "public/" + ns

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		CheckDestroy:      testPulsarNamespaceDestroy,
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				ResourceName:  "pulsar_namespace.test",
				ImportState:   true,
				Config:        testPulsarExistingNamespaceWithoutOptionals(testWebServiceURL, ns),
				ImportStateId: id,
				ExpectError:   regexp.MustCompile("namespace not found in Pulsar"),
			},
		},
	})
}

func TestNamespaceExternallyRemoved(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
				),
			},
			{
				PreConfig: func() {
					client, err := sharedClient(testWebServiceURL)
					if err != nil {
						t.Fatalf("ERROR_GETTING_PULSAR_CLIENT: %v", err)
					}

					conn := client.(admin.Client)
					if err = conn.Namespaces().DeleteNamespace(tName + "/" + nsName); err != nil {
						t.Fatalf("ERROR_DELETING_TEST_NS: %v", err)
					}
				},
				Config:             testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestNamespaceWithUndefinedOptionalsDrift(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithUndefinedOptionalsInNsConf(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
				),
			},
			{
				Config: testPulsarNamespaceWithUndefinedOptionalsInNsConf(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
				),
				ExpectNonEmptyPlan: false,
			},
			{
				Config:             testPulsarNamespaceWithUndefinedOptionalsInNsConf(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestNamespaceReplicationClustersDrift(t *testing.T) {

	resourceName := "pulsar_namespace.test"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				Config: testPulsarNamespaceWithMultipleReplicationClusters(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
				),
			},
			{
				Config:             testPulsarNamespaceWithMultipleReplicationClusters(testWebServiceURL, cName, tName, nsName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				Config: testPulsarNamespace(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
				),
			},
		},
	})
}

func createNamespace(t *testing.T, id string) {
	client, err := sharedClient(testWebServiceURL)
	if err != nil {
		t.Fatalf("ERROR_GETTING_PULSAR_CLIENT: %v", err)
	}

	conn := client.(admin.Client)
	if err = conn.Namespaces().CreateNamespace(id); err != nil {
		t.Fatalf("ERROR_CREATING_TEST_NS: %v", err)
	}
}

//nolint:unparam
func testPulsarNamespaceExists(ns string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[ns]
		if !ok {
			return fmt.Errorf("NOT_FOUND: %s", ns)
		}

		client := getClientFromMeta(testAccProvider.Meta()).Namespaces()

		if rs.Primary.ID == "" || !strings.Contains(rs.Primary.ID, "/") {
			return fmt.Errorf(`ERROR_NAMESPACE_ID_INVALID: "%s"`, rs.Primary.ID)
		}

		// id is the full path of the namespace, tenant-name/namespace-name
		// split would give us [tenant-name, namespace-name]
		nsParts := strings.Split(rs.Primary.ID, "/")

		nsList, err := client.GetNamespaces(nsParts[0])
		if err != nil {
			return fmt.Errorf("ERROR_READ_NAMESPACE_DATA: %w\n input data: %s", err, nsParts[0])
		}

		for _, ns := range nsList {

			if ns == rs.Primary.ID {
				return nil
			}
		}

		return fmt.Errorf(`ERROR_RESOURCE_NAMESPACE_DOES_NOT_EXISTS: "%s"`, ns)
	}
}

func testNamespaceBundleCount(namespace string, want int) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		policies, err := getClientFromMeta(testAccProvider.Meta()).Namespaces().GetPolicies(namespace)
		if err != nil {
			return fmt.Errorf("get namespace bundle count: %w", err)
		}
		if policies.Bundles == nil {
			return fmt.Errorf("namespace %q has no bundle data", namespace)
		}
		if policies.Bundles.NumBundles != want {
			return fmt.Errorf(
				"namespace %q bundle count is %d, want %d",
				namespace,
				policies.Bundles.NumBundles,
				want,
			)
		}
		return nil
	}
}

func testNamespaceImported() resource.ImportStateCheckFunc {
	return func(s []*terraform.InstanceState) error {
		if len(s) != 1 {
			return fmt.Errorf("expected %d states, got %d: %#v", 1, len(s), s)
		}

		attrs := s[0].Attributes
		if len(attrs) != 15 {
			return fmt.Errorf("expected %d attrs, got %d: %#v", 15, len(attrs), attrs)
		}

		if got := attrs[backlogQuotaManagedTypesStateAttr+".#"]; got != "0" {
			return fmt.Errorf("expected imported backlog quota ownership to be empty, got %q", got)
		}

		return nil
	}
}

func testPulsarNamespaceDestroy(s *terraform.State) error {
	client := getClientFromMeta(testAccProvider.Meta()).Namespaces()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "pulsar_namespace" {
			continue
		}

		// id is the full path of the namespace, in the format of tenant-name/namespace-name
		// split would give us [tenant-name, namespace-name]
		if rs.Primary.ID == "" || !strings.Contains(rs.Primary.ID, "/") {
			return fmt.Errorf(`ERROR_INVALID_RESOURCE_ID: "%s"`, rs.Primary.ID)
		}

		nsParts := strings.Split(rs.Primary.ID, "/")

		nsList, err := client.GetNamespaces(nsParts[0])
		if err != nil {
			return nil
		}

		for _, ns := range nsList {
			if ns == rs.Primary.ID {
				return fmt.Errorf("ERROR_RESOURCE_NAMESPACE_STILL_EXISTS: %s", ns)
			}
		}
	}

	return nil
}

func testPulsarNamespaceWithoutOptionals(wsURL, cluster, tenant, ns string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"
}
`, wsURL, cluster, tenant, ns)
}

func testPulsarNamespaceBundles(wsURL, cluster, tenant, namespace string, bundles int) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }
}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"
  bundles   = %d
}
`, wsURL, cluster, tenant, namespace, bundles)
}

func testPulsarNamespace(wsURL, cluster, tenant, ns string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"

  enable_deduplication = true

  namespace_config {
    anti_affinity = "anti-aff"
    is_allow_auto_update_schema = false
    max_consumers_per_subscription = "50"
    max_consumers_per_topic = "50"
    max_producers_per_topic = "50"
    message_ttl_seconds = "86400"
    offload_threshold_size_in_mb = "100"
    replication_clusters = ["standalone"]
    schema_auto_update_compatibility_strategy = "ForwardTransitive"
    schema_compatibility_strategy = "BackwardTransitive"
    subscription_expiration_time_minutes = 90
  }

  dispatch_rate {
    dispatch_msg_throttling_rate  = 50
    rate_period_seconds           = 50
    dispatch_byte_throttling_rate = 2048
  }

  subscription_dispatch_rate {
    dispatch_msg_throttling_rate  = 50
    rate_period_seconds           = 50
    dispatch_byte_throttling_rate = 2048
  }

  retention_policies {
    retention_minutes    = "1600"
    retention_size_in_mb = "10000"
  }

  persistence_policies {
    bookkeeper_ensemble                   = 2
    bookkeeper_write_quorum               = 2
    bookkeeper_ack_quorum                 = 2
    managed_ledger_max_mark_delete_rate   = 0.0
  }

  backlog_quota {
    limit_bytes  = "10000000000"
    limit_seconds = "-1"
    policy = "producer_request_hold"
    type = "destination_storage"
	}

	permission_grant {
		role 		= "some-role-1"
		actions = ["produce", "consume", "functions"]
	}

	permission_grant {
		role 		= "some-role-2"
		actions = ["produce", "consume"]
	}

	topic_auto_creation {
		enable = true
		type = "partitioned"
		partitions = 3
	}
}
`, wsURL, cluster, tenant, ns)
}

func testPulsarNamespaceWithUndefinedOptionalsInNsConf(wsURL, cluster, tenant, ns string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"

  namespace_config {
    anti_affinity                  = "anti-aff"
    max_producers_per_topic        = "50"
  }

}
`, wsURL, cluster, tenant, ns)
}

func testPulsarExistingNamespaceWithoutOptionals(wsURL, ns string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_namespace" "test" {
  tenant    = "public"
  namespace = "%s"
}
`, wsURL, ns)
}

func testPulsarNamespaceWithPermissionGrants(wsURL, cluster, tenant, ns string, permissionGrants string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
	namespace = "%s"

	%s
}
`, wsURL, cluster, tenant, ns, permissionGrants)
}

func testPulsarNamespaceWithTopicAutoCreation(wsURL, cluster, tenant, ns string, topicAutoCreation string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
	namespace = "%s"

	%s
}
`, wsURL, cluster, tenant, ns, topicAutoCreation)
}

func testPulsarNamespaceWithInactiveTopic(wsURL, cluster, tenant, ns string, inactiveTopic string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
	namespace = "%s"

	%s
}
`, wsURL, cluster, tenant, ns, inactiveTopic)
}

func testPulsarNamespaceWithMultipleReplicationClusters(wsURL, cluster, tenant, ns string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }

}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"

  enable_deduplication = true

  namespace_config {
    anti_affinity                  = "anti-aff"
    max_consumers_per_subscription = "50"
    max_consumers_per_topic        = "50"
    max_producers_per_topic        = "50"
    message_ttl_seconds            = "86400"
    replication_clusters           = [pulsar_cluster.test_cluster.cluster]
    is_allow_auto_update_schema    = false
	offload_threshold_size_in_mb   = "100"
  }

  dispatch_rate {
    dispatch_msg_throttling_rate  = 50
    rate_period_seconds           = 50
    dispatch_byte_throttling_rate = 2048
  }

  subscription_dispatch_rate {
    dispatch_msg_throttling_rate  = 50
    rate_period_seconds           = 50
    dispatch_byte_throttling_rate = 2048
  }

  retention_policies {
    retention_minutes    = "1600"
    retention_size_in_mb = "10000"
  }

  persistence_policies {
    bookkeeper_ensemble                   = 2
    bookkeeper_write_quorum               = 2
    bookkeeper_ack_quorum                 = 2
    managed_ledger_max_mark_delete_rate   = 0.0
  }

  backlog_quota {
    limit_bytes  = "10000000000"
    limit_seconds = "-1"
    policy = "producer_request_hold"
    type = "destination_storage"
	}

	permission_grant {
		role 		= "some-role-1"
		actions = ["produce", "consume", "functions"]
	}

	permission_grant {
		role 		= "some-role-2"
		actions = ["produce", "consume"]
	}

	topic_auto_creation {
		enable = true
		type = "partitioned"
		partitions = 3
	}
}
`, wsURL, cluster, tenant, ns)
}

func TestNamespaceDoesNotInterfereWithExternalPermissions(t *testing.T) {
	resourceName := "pulsar_namespace.test_namespace"
	cName := acctest.RandString(10)
	tName := acctest.RandString(10)
	nsName := acctest.RandString(10)
	externalRole := acctest.RandString(10) + "-external"
	namespaceRole := acctest.RandString(10) + "-ns-role"

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		IDRefreshName:     resourceName,
		CheckDestroy:      testPulsarNamespaceDestroy,
		Steps: []resource.TestStep{
			{
				// Step 1: Create basic namespace, then manually add external permission via API
				Config: testPulsarBasicNamespace(testWebServiceURL, cName, tName, nsName),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists("pulsar_namespace.test_namespace"),
					// After namespace is created, add external permission via API
					func(s *terraform.State) error {
						// Simulate external team adding permission via API (not Terraform)
						client, err := sharedClient(testWebServiceURL)
						if err != nil {
							return fmt.Errorf("ERROR_GETTING_PULSAR_CLIENT: %v", err)
						}

						conn := client.(admin.Client)
						nsFullName := tName + "/" + nsName

						nsName, err := utils.GetNamespaceName(nsFullName)
						if err != nil {
							return fmt.Errorf("ERROR_PARSING_NAMESPACE: %v", err)
						}

						// Add external permission (simulating standalone permission resource)
						externalActions := []utils.AuthAction{utils.AuthAction("produce")}
						if err = conn.Namespaces().GrantNamespacePermission(*nsName, externalRole, externalActions); err != nil {
							return fmt.Errorf("ERROR_GRANTING_EXTERNAL_PERMISSION: %v", err)
						}
						return nil
					},
					// Verify the external permission was created
					testPermissionExists(tName+"/"+nsName, externalRole),
				),
			},
			{
				// Step 2: Add namespace resource with its own permissions
				// External permission should NOT be removed
				Config: testPulsarNamespaceWithOwnPermissions(testWebServiceURL, cName, tName, nsName,
					namespaceRole, `["produce", "consume"]`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					// Namespace should only show its managed permission
					resource.TestCheckResourceAttr(resourceName, "permission_grant.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.role", namespaceRole),
					// External permission should still exist in Pulsar
					testPermissionExists(tName+"/"+nsName, externalRole),
				),
			},
			{
				// Step 3: Update namespace permission - external permission should remain untouched
				Config: testPulsarNamespaceWithOwnPermissions(testWebServiceURL, cName, tName, nsName,
					namespaceRole, `["produce", "consume", "functions"]`),
				Check: resource.ComposeTestCheckFunc(
					testPulsarNamespaceExists(resourceName),
					// Namespace permission should be updated
					resource.TestCheckResourceAttr(resourceName, "permission_grant.#", "1"),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.role", namespaceRole),
					resource.TestCheckResourceAttr(resourceName, "permission_grant.0.actions.#", "3"),
					// External permission should still exist and be unchanged
					testPermissionExists(tName+"/"+nsName, externalRole),
				),
			},
		},
	})
}

func testPulsarBasicNamespace(wsURL, cluster, tenant, namespace string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }
}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test_namespace" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"
}
`, wsURL, cluster, tenant, namespace)
}

func testPulsarNamespaceWithOwnPermissions(wsURL, cluster, tenant, namespace, role string, actions string) string {
	return fmt.Sprintf(`
provider "pulsar" {
  web_service_url = "%s"
}

resource "pulsar_cluster" "test_cluster" {
  cluster = "%s"

  cluster_data {
    web_service_url    = "http://localhost:8080"
    broker_service_url = "pulsar://localhost:6050"
    peer_clusters      = ["standalone"]
  }
}

resource "pulsar_tenant" "test_tenant" {
  tenant           = "%s"
  allowed_clusters = [pulsar_cluster.test_cluster.cluster, "standalone"]
}

resource "pulsar_namespace" "test_namespace" {
  tenant    = pulsar_tenant.test_tenant.tenant
  namespace = "%s"

  permission_grant {
    role    = "%s"
    actions = %s
  }
}
`, wsURL, cluster, tenant, namespace, role, actions)
}

func testPermissionExists(namespace, role string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := getClientFromMeta(testAccProvider.Meta()).Namespaces()

		nsName, err := utils.GetNamespaceName(namespace)
		if err != nil {
			return fmt.Errorf("ERROR_PARSING_NAMESPACE: %w", err)
		}

		permissions, err := client.GetNamespacePermissions(*nsName)
		if err != nil {
			return fmt.Errorf("ERROR_READ_NAMESPACE_PERMISSIONS: %w", err)
		}

		if _, exists := permissions[role]; !exists {
			return fmt.Errorf("permission for role %s should exist", role)
		}

		return nil
	}
}

func testNamespaceInactiveTopicPolicy(
	namespace string,
	shouldExist bool,
	expectedEnableDelete bool,
	expectedDurationSeconds int,
	expectedDeleteMode string,
) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client := getClientFromMeta(testAccProvider.Meta()).Namespaces()

		nsName, err := utils.GetNamespaceName(namespace)
		if err != nil {
			return fmt.Errorf("ERROR_PARSING_NAMESPACE: %w", err)
		}

		policies, err := client.GetInactiveTopicPolicies(*nsName)
		if !shouldExist {
			if err != nil && isIgnorableNotFoundError(err) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("ERROR_GETTING_NAMESPACE_INACTIVE_TOPIC_POLICIES: %w", err)
			}
			if isInactiveTopicPoliciesUnset(policies) {
				return nil
			}
			return fmt.Errorf("expected inactive topic policies to be removed, but got: %+v", policies)
		}

		if err != nil {
			return fmt.Errorf("ERROR_GETTING_NAMESPACE_INACTIVE_TOPIC_POLICIES: %w", err)
		}

		if policies.InactiveTopicDeleteMode == nil {
			return fmt.Errorf("expected inactive topic delete mode to be present")
		}

		if policies.DeleteWhileInactive != expectedEnableDelete {
			return fmt.Errorf("expected delete_while_inactive=%t, got=%t", expectedEnableDelete, policies.DeleteWhileInactive)
		}

		if policies.MaxInactiveDurationSeconds != expectedDurationSeconds {
			return fmt.Errorf(
				"expected max_inactive_duration_seconds=%d, got=%d",
				expectedDurationSeconds,
				policies.MaxInactiveDurationSeconds,
			)
		}

		if policies.InactiveTopicDeleteMode.String() != expectedDeleteMode {
			return fmt.Errorf(
				"expected delete_mode=%s, got=%s",
				expectedDeleteMode,
				policies.InactiveTopicDeleteMode.String(),
			)
		}

		return nil
	}
}

func isInactiveTopicPoliciesUnset(policies utils.InactiveTopicPolicies) bool {
	modeUnset := policies.InactiveTopicDeleteMode == nil || policies.InactiveTopicDeleteMode.String() == ""
	return modeUnset && policies.MaxInactiveDurationSeconds == 0 && !policies.DeleteWhileInactive
}
