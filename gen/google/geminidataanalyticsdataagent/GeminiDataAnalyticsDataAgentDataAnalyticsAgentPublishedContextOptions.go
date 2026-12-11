package geminidataanalyticsdataagent


type GeminiDataAnalyticsDataAgentDataAnalyticsAgentPublishedContextOptions struct {
	// analysis block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#analysis GeminiDataAnalyticsDataAgent#analysis}
	Analysis *GeminiDataAnalyticsDataAgentDataAnalyticsAgentPublishedContextOptionsAnalysis `field:"optional" json:"analysis" yaml:"analysis"`
	// datasource block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#datasource GeminiDataAnalyticsDataAgent#datasource}
	Datasource *GeminiDataAnalyticsDataAgentDataAnalyticsAgentPublishedContextOptionsDatasource `field:"optional" json:"datasource" yaml:"datasource"`
	// Optional. The model to use for the agent loop.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#model GeminiDataAnalyticsDataAgent#model}
	Model *string `field:"optional" json:"model" yaml:"model"`
}

