package vertexaipersistentresource


type VertexAiPersistentResourcePscInterfaceConfigDnsPeeringConfigs struct {
	// The DNS name suffix of the zone being peered to, e.g., "my-internal-domain.corp.". Must end with a dot.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_persistent_resource#domain VertexAiPersistentResource#domain}
	Domain *string `field:"required" json:"domain" yaml:"domain"`
	// The VPC network name in the target_project where the DNS zone specified by 'domain' is visible.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_persistent_resource#target_network VertexAiPersistentResource#target_network}
	TargetNetwork *string `field:"required" json:"targetNetwork" yaml:"targetNetwork"`
	// The project ID hosting the Cloud DNS managed zone that contains the 'domain'.
	//
	// The Vertex AI Service Agent requires the
	// dns.peer role on this project.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_persistent_resource#target_project VertexAiPersistentResource#target_project}
	TargetProject *string `field:"required" json:"targetProject" yaml:"targetProject"`
}

