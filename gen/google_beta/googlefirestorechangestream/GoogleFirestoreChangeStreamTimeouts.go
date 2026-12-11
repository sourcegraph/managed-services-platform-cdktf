package googlefirestorechangestream


type GoogleFirestoreChangeStreamTimeouts struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_change_stream#create GoogleFirestoreChangeStream#create}.
	Create *string `field:"optional" json:"create" yaml:"create"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_change_stream#delete GoogleFirestoreChangeStream#delete}.
	Delete *string `field:"optional" json:"delete" yaml:"delete"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_firestore_change_stream#update GoogleFirestoreChangeStream#update}.
	Update *string `field:"optional" json:"update" yaml:"update"`
}

