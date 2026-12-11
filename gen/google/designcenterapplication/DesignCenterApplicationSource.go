package designcenterapplication


type DesignCenterApplicationSource struct {
	// Application template revision URI.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/design_center_application#application_template_revision DesignCenterApplication#application_template_revision}
	ApplicationTemplateRevision *string `field:"optional" json:"applicationTemplateRevision" yaml:"applicationTemplateRevision"`
}

