package apigeedatastore


type ApigeeDatastoreTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/apigee_datastore#create ApigeeDatastore#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/apigee_datastore#delete ApigeeDatastore#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/7.46.2/docs/resources/apigee_datastore#update ApigeeDatastore#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

