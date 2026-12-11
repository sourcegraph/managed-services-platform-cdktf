package dialogflowgenerator


type DialogflowGeneratorSummarizationContextFewShotExamplesOutput struct {
	// summary_suggestion block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#summary_suggestion DialogflowGenerator#summary_suggestion}
	SummarySuggestion *DialogflowGeneratorSummarizationContextFewShotExamplesOutputSummarySuggestion `field:"optional" json:"summarySuggestion" yaml:"summarySuggestion"`
	// tool_call_info block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/dialogflow_generator#tool_call_info DialogflowGenerator#tool_call_info}
	ToolCallInfo interface{} `field:"optional" json:"toolCallInfo" yaml:"toolCallInfo"`
}

