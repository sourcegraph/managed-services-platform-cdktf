package googledataplexdataproduct


type GoogleDataplexDataProductAccessGroupsPrincipal struct {
	// Email of the Google Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_data_product#google_group GoogleDataplexDataProduct#google_group}
	GoogleGroup *string `field:"optional" json:"googleGroup" yaml:"googleGroup"`
	// Specifies the email of the producer service account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_dataplex_data_product#service_account GoogleDataplexDataProduct#service_account}
	ServiceAccount *string `field:"optional" json:"serviceAccount" yaml:"serviceAccount"`
}

