package geminidataanalyticsdataagent


type GeminiDataAnalyticsDataAgentDataAnalyticsAgentPublishedContextLookerGoldenQueriesLookerQuery struct {
	// Required. The LookML explore used to generate the query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#explore GeminiDataAnalyticsDataAgent#explore}
	Explore *string `field:"required" json:"explore" yaml:"explore"`
	// Required. The LookML model used to generate the query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#model GeminiDataAnalyticsDataAgent#model}
	Model *string `field:"required" json:"model" yaml:"model"`
	// Optional. The short alphanumeric identifier for the query, used for share links and Explore URLs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#client_id GeminiDataAnalyticsDataAgent#client_id}
	ClientId *string `field:"optional" json:"clientId" yaml:"clientId"`
	// Optional. The fields to retrieve from the explore.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#fields GeminiDataAnalyticsDataAgent#fields}
	Fields *[]*string `field:"optional" json:"fields" yaml:"fields"`
	// filters block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#filters GeminiDataAnalyticsDataAgent#filters}
	Filters interface{} `field:"optional" json:"filters" yaml:"filters"`
	// Optional. Limit in the query.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#limit GeminiDataAnalyticsDataAgent#limit}
	Limit *string `field:"optional" json:"limit" yaml:"limit"`
	// Optional. The primary identifier for the query resource in Looker.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#query_id GeminiDataAnalyticsDataAgent#query_id}
	QueryId *string `field:"optional" json:"queryId" yaml:"queryId"`
	// Optional. The sorts to apply to the explore.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#sorts GeminiDataAnalyticsDataAgent#sorts}
	Sorts *[]*string `field:"optional" json:"sorts" yaml:"sorts"`
}

