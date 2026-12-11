package googlecestoolset

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type GoogleCesToolsetConfig struct {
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
	// Resource ID segment making up resource 'name'. It identifies the resource within its parent collection as described in https://google.aip.dev/122.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#app GoogleCesToolset#app}
	App *string `field:"required" json:"app" yaml:"app"`
	// Resource ID segment making up resource 'name'. It identifies the resource within its parent collection as described in https://google.aip.dev/122.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#location GoogleCesToolset#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The ID to use for the toolset, which will become the final component of the toolset's resource name.
	//
	// If not provided, a unique ID will be
	// automatically assigned for the toolset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#toolset_id GoogleCesToolset#toolset_id}
	ToolsetId *string `field:"required" json:"toolsetId" yaml:"toolsetId"`
	// connector_toolset block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#connector_toolset GoogleCesToolset#connector_toolset}
	ConnectorToolset *GoogleCesToolsetConnectorToolset `field:"optional" json:"connectorToolset" yaml:"connectorToolset"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#deletion_policy GoogleCesToolset#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// The description of the toolset.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#description GoogleCesToolset#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The display name of the toolset. Must be unique within the same app.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#display_name GoogleCesToolset#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// Possible values: SYNCHRONOUS ASYNCHRONOUS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#execution_type GoogleCesToolset#execution_type}
	ExecutionType *string `field:"optional" json:"executionType" yaml:"executionType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#id GoogleCesToolset#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// mcp_toolset block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#mcp_toolset GoogleCesToolset#mcp_toolset}
	McpToolset *GoogleCesToolsetMcpToolset `field:"optional" json:"mcpToolset" yaml:"mcpToolset"`
	// open_api_toolset block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#open_api_toolset GoogleCesToolset#open_api_toolset}
	OpenApiToolset *GoogleCesToolsetOpenApiToolset `field:"optional" json:"openApiToolset" yaml:"openApiToolset"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#project GoogleCesToolset#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// The timeout for the toolset execution.
	//
	// If not set, the default timeout is
	// 30 seconds for 'SYNCHRONOUS' toolsets and 60 seconds for 'ASYNCHRONOUS'
	// toolsets.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#timeout GoogleCesToolset#timeout}
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#timeouts GoogleCesToolset#timeouts}
	Timeouts *GoogleCesToolsetTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// tool_fake_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_ces_toolset#tool_fake_config GoogleCesToolset#tool_fake_config}
	ToolFakeConfig *GoogleCesToolsetToolFakeConfig `field:"optional" json:"toolFakeConfig" yaml:"toolFakeConfig"`
}

