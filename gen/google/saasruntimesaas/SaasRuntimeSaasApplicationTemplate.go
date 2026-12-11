package saasruntimesaas


type SaasRuntimeSaasApplicationTemplate struct {
	// Reference to the ApplicationTemplate resource, in the format 'projects/{project}/locations/{location}/spaces/{space}/applicationTemplates/{applicationTemplate}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_saas#application_template SaasRuntimeSaas#application_template}
	ApplicationTemplate *string `field:"required" json:"applicationTemplate" yaml:"applicationTemplate"`
	// Revision of the ApplicationTemplate to import, as a full resource name prefixed by 'application_template': 'projects/{project}/locations/{location}/spaces/{space}/applicationTemplates/{applicationTemplate}/revisions/{revision}'.
	//
	// Changes to the revision trigger a new import. If empty, the service
	// stores 'application_template' but doesn't import it.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/saas_runtime_saas#revision SaasRuntimeSaas#revision}
	Revision *string `field:"optional" json:"revision" yaml:"revision"`
}

