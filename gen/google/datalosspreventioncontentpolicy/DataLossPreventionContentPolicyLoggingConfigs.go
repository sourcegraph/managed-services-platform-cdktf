package datalosspreventioncontentpolicy


type DataLossPreventionContentPolicyLoggingConfigs struct {
	// log_to_big_query block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/data_loss_prevention_content_policy#log_to_big_query DataLossPreventionContentPolicy#log_to_big_query}
	LogToBigQuery *DataLossPreventionContentPolicyLoggingConfigsLogToBigQuery `field:"optional" json:"logToBigQuery" yaml:"logToBigQuery"`
}

