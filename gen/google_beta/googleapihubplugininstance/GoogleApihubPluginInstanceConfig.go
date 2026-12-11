package googleapihubplugininstance

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type GoogleApihubPluginInstanceConfig struct {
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
	// The display name for this plugin instance. Max length is 255 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#display_name GoogleApihubPluginInstance#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// Resource ID segment making up resource 'name'. It identifies the resource within its parent collection as described in https://google.aip.dev/122.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#location GoogleApihubPluginInstance#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// Resource ID segment making up resource 'name'. It identifies the resource within its parent collection as described in https://google.aip.dev/122.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#plugin GoogleApihubPluginInstance#plugin}
	Plugin *string `field:"required" json:"plugin" yaml:"plugin"`
	// The ID to use for the plugin instance, which will become the final component of the plugin instance's resource name.
	//
	// This field is optional.
	//
	// * If provided, the same will be used. The service will throw an error if
	// the specified id is already used by another plugin instance in the plugin
	// resource.
	// * If not provided, a system generated id will be used.
	//
	// This value should be 4-63 characters, and valid characters
	// are /a-z[0-9]-_/.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#plugin_instance_id GoogleApihubPluginInstance#plugin_instance_id}
	PluginInstanceId *string `field:"required" json:"pluginInstanceId" yaml:"pluginInstanceId"`
	// actions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#actions GoogleApihubPluginInstance#actions}
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// auth_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#auth_config GoogleApihubPluginInstance#auth_config}
	AuthConfig *GoogleApihubPluginInstanceAuthConfig `field:"optional" json:"authConfig" yaml:"authConfig"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#deletion_policy GoogleApihubPluginInstance#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// The display name for this plugin instance. Max length is 255 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#disable GoogleApihubPluginInstance#disable}
	Disable interface{} `field:"optional" json:"disable" yaml:"disable"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#id GoogleApihubPluginInstance#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#project GoogleApihubPluginInstance#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// Optional.
	//
	// The source project id of the plugin instance. This will be the id of runtime project in case of gcp based plugins and org id in case of non gcp based plugins. This field will be a required field for Google provided on-ramp plugins.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#source_project_id GoogleApihubPluginInstance#source_project_id}
	SourceProjectId *string `field:"optional" json:"sourceProjectId" yaml:"sourceProjectId"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_apihub_plugin_instance#timeouts GoogleApihubPluginInstance#timeouts}
	Timeouts *GoogleApihubPluginInstanceTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

