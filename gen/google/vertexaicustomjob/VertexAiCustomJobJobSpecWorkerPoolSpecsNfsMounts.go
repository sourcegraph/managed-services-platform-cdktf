package vertexaicustomjob


type VertexAiCustomJobJobSpecWorkerPoolSpecsNfsMounts struct {
	// Destination mount path. The path must be absolute.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#mount_point VertexAiCustomJob#mount_point}
	MountPoint *string `field:"required" json:"mountPoint" yaml:"mountPoint"`
	// Source path exported from NFS database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#path VertexAiCustomJob#path}
	Path *string `field:"required" json:"path" yaml:"path"`
	// IP address of the NFS server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#server VertexAiCustomJob#server}
	Server *string `field:"required" json:"server" yaml:"server"`
}

