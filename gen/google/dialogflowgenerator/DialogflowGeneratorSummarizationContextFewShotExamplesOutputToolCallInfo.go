package dialogflowgenerator


type DialogflowGeneratorSummarizationContextFewShotExamplesOutputToolCallInfo struct {
	// tool_call block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#tool_call DialogflowGenerator#tool_call}
	ToolCall *DialogflowGeneratorSummarizationContextFewShotExamplesOutputToolCallInfoToolCall `field:"required" json:"toolCall" yaml:"toolCall"`
	// tool_call_result block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#tool_call_result DialogflowGenerator#tool_call_result}
	ToolCallResult *DialogflowGeneratorSummarizationContextFewShotExamplesOutputToolCallInfoToolCallResult `field:"required" json:"toolCallResult" yaml:"toolCallResult"`
}

