package geminidataanalyticsdataagent


type GeminiDataAnalyticsDataAgentDataAnalyticsAgentPublishedContextOptionsDatasource struct {
	// Optional. Limits the bytes billed for each BigQuery query job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/gemini_data_analytics_data_agent#big_query_max_billed_bytes GeminiDataAnalyticsDataAgent#big_query_max_billed_bytes}
	BigQueryMaxBilledBytes *float64 `field:"optional" json:"bigQueryMaxBilledBytes" yaml:"bigQueryMaxBilledBytes"`
}

