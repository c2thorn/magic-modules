package dialogflow_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-provider-google/google/acctest"
	"github.com/hashicorp/terraform-provider-google/google/envvar"
	"github.com/hashicorp/terraform-provider-google/google/services/dialogflow"
	_ "github.com/hashicorp/terraform-provider-google/google/services/resourcemanager"
	transport_tpg "github.com/hashicorp/terraform-provider-google/google/transport"
)

func TestAccDialogflowVersion_update(t *testing.T) {
	t.Parallel()

	context := map[string]interface{}{
		"org_id":          envvar.GetTestOrgFromEnv(t),
		"billing_account": envvar.GetTestBillingAccountFromEnv(t),
		"random_suffix":   acctest.RandString(t, 10),
	}

	acctest.VcrTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccTestPreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(t),
		Steps: []resource.TestStep{
			{
				Config: testAccDialogflowVersion_full1(context),
			},
			{
				ResourceName: "google_dialogflow_version.foobar",
				RefreshState: true,
			},
			{
				Config: testAccDialogflowVersion_full2(context),
			},
			{
				ResourceName: "google_dialogflow_version.foobar",
				RefreshState: true,
			},
		},
	})
}

func testAccDialogflowVersion_full1(context map[string]interface{}) string {
	return acctest.Nprintf(`
	resource "google_project" "agent_project" {
		name = "tf-test-dialogflow-%{random_suffix}"
		project_id = "tf-test-dialogflow-%{random_suffix}"
		org_id     = "%{org_id}"
		billing_account = "%{billing_account}"
		deletion_policy = "DELETE"
	}

	resource "google_project_service" "agent_project" {
		project = google_project.agent_project.project_id
		service = "dialogflow.googleapis.com"
		disable_dependent_services = false
	}

	resource "google_service_account" "dialogflow_service_account" {
		account_id = "tf-test-dialogflow-%{random_suffix}"
	}

	resource "google_project_iam_member" "agent_create" {
		project = google_project_service.agent_project.project
		role    = "roles/dialogflow.admin"
		member  = "serviceAccount:${google_service_account.dialogflow_service_account.email}"
	}

	resource "google_dialogflow_agent" "agent" {
		project = google_project.agent_project.project_id
		display_name = "tf-test-agent-%{random_suffix}"
		default_language_code = "en"
		time_zone = "America/New_York"
		depends_on = [google_project_iam_member.agent_create]
	}

	resource "google_dialogflow_version" "foobar" {
		depends_on = [google_dialogflow_agent.agent]
		parent = "projects/${google_project.agent_project.project_id}/agent"
		description = "tf-test-description-%{random_suffix}"
	}
	`, context)
}

func testAccDialogflowVersion_full2(context map[string]interface{}) string {
	return acctest.Nprintf(`
	resource "google_project" "agent_project" {
		name = "tf-test-dialogflow-%{random_suffix}"
		project_id = "tf-test-dialogflow-%{random_suffix}"
		org_id     = "%{org_id}"
		billing_account = "%{billing_account}"
		deletion_policy = "DELETE"
	}

	resource "google_project_service" "agent_project" {
		project = google_project.agent_project.project_id
		service = "dialogflow.googleapis.com"
		disable_dependent_services = false
	}

	resource "google_service_account" "dialogflow_service_account" {
		account_id = "tf-test-dialogflow-%{random_suffix}"
	}
	
	resource "google_project_iam_member" "agent_create" {
		project = google_project_service.agent_project.project
		role    = "roles/dialogflow.admin"
		member  = "serviceAccount:${google_service_account.dialogflow_service_account.email}"
	}

	resource "google_dialogflow_agent" "agent" {
		project = google_project.agent_project.project_id
		display_name = "tf-test-agent-%{random_suffix}"
		default_language_code = "en"
		time_zone = "America/New_York"
		depends_on = [google_project_iam_member.agent_create]
	}

	resource "google_dialogflow_version" "foobar" {
		depends_on = [google_dialogflow_agent.agent]
		parent = "projects/${google_project.agent_project.project_id}/agent"
		description = "tf-test-version-%{random_suffix}2"
	}
	`, context)
}

func TestAccDialogflowVersion_regionalLocation(t *testing.T) {
	t.Parallel()

	orgID := envvar.GetTestOrgFromEnv(t)
	billingAccount := envvar.GetTestBillingAccountFromEnv(t)
	randomSuffix := acctest.RandString(t, 10)
	projectID := "tf-test-dialogflow-" + randomSuffix
	location := "europe-west2"

	context := map[string]interface{}{
		"org_id":          orgID,
		"billing_account": billingAccount,
		"project_id":      projectID,
		"location":        location,
		"random_suffix":   randomSuffix,
	}

	acctest.VcrTest(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccTestPreCheck(t) },
		ProtoV5ProviderFactories: acctest.ProtoV5ProviderFactories(t),
		ExternalProviders: map[string]resource.ExternalProvider{
			"time": {
				Source: "registry.terraform.io/hashicorp/time",
			},
		},
		CheckDestroy: testAccCheckDialogflowVersionDestroyProducer(t),
		Steps: []resource.TestStep{
			{
				// Provision the isolated project first so the SDKv2 provider
				// (with its VCR transport when recording/replaying) is cached
				// before PreConfig creates the regional agent in Step 2.
				Config: testAccDialogflowVersion_regionalLocationProject(context),
			},
			{
				PreConfig: func() {
					config := acctest.GoogleProviderConfig(t)
					billingProject := projectID
					if config.BillingProject != "" {
						billingProject = config.BillingProject
					}
					baseURL := transport_tpg.BaseUrl(dialogflow.Product, config)
					if strings.HasPrefix(baseURL, "https://dialogflow.") {
						baseURL = strings.Replace(baseURL, "https://dialogflow.", fmt.Sprintf("https://%s-dialogflow.", location), 1)
					}
					agentURL := fmt.Sprintf("%sprojects/%s/locations/%s/agent", baseURL, projectID, location)
					_, err := transport_tpg.SendRequest(transport_tpg.SendRequestOptions{
						Config:    config,
						Method:    "POST",
						Project:   billingProject,
						RawURL:    agentURL,
						UserAgent: config.UserAgent,
						Body: map[string]interface{}{
							"displayName":         fmt.Sprintf("tf-test-regional-agent-%s", randomSuffix),
							"defaultLanguageCode": "en",
							"timeZone":            "Europe/London",
						},
					})
					if err != nil {
						t.Fatalf("Error creating regional Dialogflow agent: %s", err)
					}
				},
				Config: testAccDialogflowVersion_regionalLocationCreate(context),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("google_dialogflow_version.regional", "parent", fmt.Sprintf("projects/%s/locations/%s/agent", projectID, location)),
					resource.TestCheckResourceAttr("google_dialogflow_version.regional", "description", fmt.Sprintf("tf-test-regional-description-%s", randomSuffix)),
					resource.TestCheckResourceAttrSet("google_dialogflow_version.regional", "name"),
					resource.TestCheckResourceAttrSet("google_dialogflow_version.regional", "version_number"),
					resource.TestCheckResourceAttrSet("google_dialogflow_version.regional", "create_time"),
					resource.TestCheckResourceAttr("google_dialogflow_version.regional", "status", "READY"),
				),
			},
			{
				ResourceName:      "google_dialogflow_version.regional",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDialogflowVersion_regionalLocationUpdate(context),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("google_dialogflow_version.regional", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("google_dialogflow_version.regional", "description", fmt.Sprintf("tf-test-regional-description-updated-%s", randomSuffix)),
					resource.TestCheckResourceAttrSet("google_dialogflow_version.regional", "create_time"),
				),
			},
			{
				ResourceName:      "google_dialogflow_version.regional",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDialogflowVersion_regionalLocationUnset(context),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("google_dialogflow_version.regional", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("google_dialogflow_version.regional", "description", ""),
					resource.TestCheckResourceAttrSet("google_dialogflow_version.regional", "create_time"),
				),
			},
			{
				ResourceName:      "google_dialogflow_version.regional",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccDialogflowVersion_regionalLocationProject(context map[string]interface{}) string {
	return acctest.Nprintf(`
resource "google_project" "project" {
  project_id      = "%{project_id}"
  name            = "%{project_id}"
  org_id          = "%{org_id}"
  billing_account = "%{billing_account}"
  deletion_policy = "DELETE"
}

resource "google_project_service" "dialogflow" {
  project            = google_project.project.project_id
  service            = "dialogflow.googleapis.com"
  disable_on_destroy = false
}

resource "time_sleep" "wait_enable_service_api" {
  depends_on = [
    google_project_service.dialogflow,
  ]
  create_duration = "30s"
}
`, context)
}

func testAccDialogflowVersion_regionalLocationCreate(context map[string]interface{}) string {
	return acctest.Nprintf(`
resource "google_project" "project" {
  project_id      = "%{project_id}"
  name            = "%{project_id}"
  org_id          = "%{org_id}"
  billing_account = "%{billing_account}"
  deletion_policy = "DELETE"
}

resource "google_project_service" "dialogflow" {
  project            = google_project.project.project_id
  service            = "dialogflow.googleapis.com"
  disable_on_destroy = false
}

resource "time_sleep" "wait_enable_service_api" {
  depends_on = [
    google_project_service.dialogflow,
  ]
  create_duration = "30s"
}

resource "google_dialogflow_version" "regional" {
  parent      = "projects/${google_project.project.project_id}/locations/%{location}/agent"
  description = "tf-test-regional-description-%{random_suffix}"
  depends_on  = [time_sleep.wait_enable_service_api]
}
`, context)
}

func testAccDialogflowVersion_regionalLocationUpdate(context map[string]interface{}) string {
	return acctest.Nprintf(`
resource "google_project" "project" {
  project_id      = "%{project_id}"
  name            = "%{project_id}"
  org_id          = "%{org_id}"
  billing_account = "%{billing_account}"
  deletion_policy = "DELETE"
}

resource "google_project_service" "dialogflow" {
  project            = google_project.project.project_id
  service            = "dialogflow.googleapis.com"
  disable_on_destroy = false
}

resource "time_sleep" "wait_enable_service_api" {
  depends_on = [
    google_project_service.dialogflow,
  ]
  create_duration = "30s"
}

resource "google_dialogflow_version" "regional" {
  parent      = "projects/${google_project.project.project_id}/locations/%{location}/agent"
  description = "tf-test-regional-description-updated-%{random_suffix}"
  depends_on  = [time_sleep.wait_enable_service_api]
}
`, context)
}

func testAccDialogflowVersion_regionalLocationUnset(context map[string]interface{}) string {
	return acctest.Nprintf(`
resource "google_project" "project" {
  project_id      = "%{project_id}"
  name            = "%{project_id}"
  org_id          = "%{org_id}"
  billing_account = "%{billing_account}"
  deletion_policy = "DELETE"
}

resource "google_project_service" "dialogflow" {
  project            = google_project.project.project_id
  service            = "dialogflow.googleapis.com"
  disable_on_destroy = false
}

resource "time_sleep" "wait_enable_service_api" {
  depends_on = [
    google_project_service.dialogflow,
  ]
  create_duration = "30s"
}

resource "google_dialogflow_version" "regional" {
  parent     = "projects/${google_project.project.project_id}/locations/%{location}/agent"
  depends_on = [time_sleep.wait_enable_service_api]
}
`, context)
}
