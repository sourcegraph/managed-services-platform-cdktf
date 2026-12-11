package chronicleenvironment

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type ChronicleEnvironmentConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktf.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktf.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktf.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktf.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// MAX_NAME_LENGTH = 256 Name of the contact for the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#contact ChronicleEnvironment#contact}
	Contact *string `field:"required" json:"contact" yaml:"contact"`
	// MAX_NAME_LENGTH = 256 Email of the contact for the environment. Multiple emails can be sepereated with the ';' character.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#contact_emails ChronicleEnvironment#contact_emails}
	ContactEmails *string `field:"required" json:"contactEmails" yaml:"contactEmails"`
	// MAX_NAME_LENGTH = 256 Phone number of the contact for the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#contact_phone ChronicleEnvironment#contact_phone}
	ContactPhone *string `field:"required" json:"contactPhone" yaml:"contactPhone"`
	// MAX_NAME_LENGTH = 256 Description of the environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#description ChronicleEnvironment#description}
	Description *string `field:"required" json:"description" yaml:"description"`
	// Name of the environment MAX_NAME_LENGTH = 256.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#display_name ChronicleEnvironment#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// Resource ID segment making up resource 'name'. It identifies the resource within its parent collection as described in https://google.aip.dev/122.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#instance ChronicleEnvironment#instance}
	Instance *string `field:"required" json:"instance" yaml:"instance"`
	// Resource ID segment making up resource 'name'. It identifies the resource within its parent collection as described in https://google.aip.dev/122.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#location ChronicleEnvironment#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// Environment data retention in months.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#retention_duration ChronicleEnvironment#retention_duration}
	RetentionDuration *float64 `field:"required" json:"retentionDuration" yaml:"retentionDuration"`
	// Environment nicknames.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#aliases_json ChronicleEnvironment#aliases_json}
	AliasesJson *string `field:"optional" json:"aliasesJson" yaml:"aliasesJson"`
	// Environment icon.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#base64_image ChronicleEnvironment#base64_image}
	Base64Image *string `field:"optional" json:"base64Image" yaml:"base64Image"`
	// data access scopes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#data_access_scopes_json ChronicleEnvironment#data_access_scopes_json}
	DataAccessScopesJson *string `field:"optional" json:"dataAccessScopesJson" yaml:"dataAccessScopesJson"`
	// Whether Terraform will be prevented from destroying the instance.
	//
	// Defaults to "DELETE".
	// When a 'terraform destroy' or 'terraform apply' would delete the instance,
	// the command will fail if this field is set to "PREVENT" in Terraform state.
	// When set to "ABANDON", the command will remove the resource from Terraform
	// management without updating or deleting the resource in the API.
	// When set to "DELETE", deleting the resource is allowed.
	//
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#deletion_policy ChronicleEnvironment#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Whether Terraform will be prevented from destroying the environment.
	//
	// Deleting an environment will remove all its data and all playbooks, environments, integrations instances, reports and agents related to the environment. Once you delete an environment, it cannot be reversed. Deleting environments via terraform destroy or terraform apply will only succeed if this field is false in the Terraform state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#deletion_protection ChronicleEnvironment#deletion_protection}
	DeletionProtection interface{} `field:"optional" json:"deletionProtection" yaml:"deletionProtection"`
	// dynamic_parameters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#dynamic_parameters ChronicleEnvironment#dynamic_parameters}
	DynamicParameters interface{} `field:"optional" json:"dynamicParameters" yaml:"dynamicParameters"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#id ChronicleEnvironment#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// URL of the environment. Used to route UI links to the correct SIEM instance when making cross-SecOps requests from SOAR.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#instance_uri ChronicleEnvironment#instance_uri}
	InstanceUri *string `field:"optional" json:"instanceUri" yaml:"instanceUri"`
	// The optional parallel SIEM instance used as a data source.
	//
	// Used to route
	// API requests to the correct SIEM instance when making cross-SecOps requests
	// from SOAR. For most customers, this is not required, since the parent
	// instance is used as the data source by default.
	// Format:
	// projects/{project}/locations/{location}/instances/{instance}
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#parallel_instance ChronicleEnvironment#parallel_instance}
	ParallelInstance *string `field:"optional" json:"parallelInstance" yaml:"parallelInstance"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#project ChronicleEnvironment#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#timeouts ChronicleEnvironment#timeouts}
	Timeouts *ChronicleEnvironmentTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The weight of the environment, enabling customers to control distribution of resources between the separate environments in a single instance of Chronicle SOAR.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/chronicle_environment#weight ChronicleEnvironment#weight}
	Weight *float64 `field:"optional" json:"weight" yaml:"weight"`
}

