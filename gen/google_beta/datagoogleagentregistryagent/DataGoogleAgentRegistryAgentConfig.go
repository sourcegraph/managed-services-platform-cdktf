package datagoogleagentregistryagent

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type DataGoogleAgentRegistryAgentConfig struct {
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
	// The location of the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/data-sources/google_agent_registry_agent#location DataGoogleAgentRegistryAgent#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The unique identifier for the Agent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/data-sources/google_agent_registry_agent#agent_id DataGoogleAgentRegistryAgent#agent_id}
	AgentId *string `field:"optional" json:"agentId" yaml:"agentId"`
	// A filter string that identifies a unique Agent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/data-sources/google_agent_registry_agent#filter DataGoogleAgentRegistryAgent#filter}
	Filter *string `field:"optional" json:"filter" yaml:"filter"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/data-sources/google_agent_registry_agent#id DataGoogleAgentRegistryAgent#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/data-sources/google_agent_registry_agent#project DataGoogleAgentRegistryAgent#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
}

