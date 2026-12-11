package bigquerydatatransferconfig


type BigqueryDataTransferConfigScheduleOptionsV2EventDrivenSchedule struct {
	// Pub/Sub subscription name used to receive events. Only the Google Cloud Storage data source supports this option. Format: projects/{project}/subscriptions/{subscription}.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/bigquery_data_transfer_config#pubsub_subscription BigqueryDataTransferConfig#pubsub_subscription}
	PubsubSubscription *string `field:"required" json:"pubsubSubscription" yaml:"pubsubSubscription"`
}

