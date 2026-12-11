package dialogflowgenerator

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type DialogflowGeneratorConfig struct {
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
	// desc.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#location DialogflowGenerator#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// agent_coaching_context block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#agent_coaching_context DialogflowGenerator#agent_coaching_context}
	AgentCoachingContext *DialogflowGeneratorAgentCoachingContext `field:"optional" json:"agentCoachingContext" yaml:"agentCoachingContext"`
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#deletion_policy DialogflowGenerator#deletion_policy}
	DeletionPolicy *string `field:"optional" json:"deletionPolicy" yaml:"deletionPolicy"`
	// Optional. Human readable description of the generator.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#description DialogflowGenerator#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// free_form_context block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#free_form_context DialogflowGenerator#free_form_context}
	FreeFormContext *DialogflowGeneratorFreeFormContext `field:"optional" json:"freeFormContext" yaml:"freeFormContext"`
	// Optional. The ID to use for the generator, which will become the final component of the generator's resource name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#generator_id DialogflowGenerator#generator_id}
	GeneratorId *string `field:"optional" json:"generatorId" yaml:"generatorId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#id DialogflowGenerator#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// inference_parameter block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#inference_parameter DialogflowGenerator#inference_parameter}
	InferenceParameter *DialogflowGeneratorInferenceParameter `field:"optional" json:"inferenceParameter" yaml:"inferenceParameter"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#project DialogflowGenerator#project}.
	Project *string `field:"optional" json:"project" yaml:"project"`
	// Optional.
	//
	// The published Large Language Model name. * To use the latest model version, specify the model name without version number. Example: text-bison * To use a stable model version, specify the version number as well. Example: text-bison@002.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#published_model DialogflowGenerator#published_model}
	PublishedModel *string `field:"optional" json:"publishedModel" yaml:"publishedModel"`
	// summarization_context block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#summarization_context DialogflowGenerator#summarization_context}
	SummarizationContext *DialogflowGeneratorSummarizationContext `field:"optional" json:"summarizationContext" yaml:"summarizationContext"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#timeouts DialogflowGenerator#timeouts}
	Timeouts *DialogflowGeneratorTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Optional. Resource names of the tools that the generator can choose from. Format: 'projects/<Project ID>/locations/<Location ID>/tools/<tool ID>'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#tools DialogflowGenerator#tools}
	Tools *[]*string `field:"optional" json:"tools" yaml:"tools"`
	// Optional.
	//
	// The trigger event of the generator. It defines when the generator is triggered in a conversation. Possible values: ["END_OF_UTTERANCE", "MANUAL_CALL", "CUSTOMER_MESSAGE", "AGENT_MESSAGE"]
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#trigger_event DialogflowGenerator#trigger_event}
	TriggerEvent *string `field:"optional" json:"triggerEvent" yaml:"triggerEvent"`
}

