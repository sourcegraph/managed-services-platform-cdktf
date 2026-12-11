package vertexaicustomjob


type VertexAiCustomJobJobSpec struct {
	// worker_pool_specs block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#worker_pool_specs VertexAiCustomJob#worker_pool_specs}
	WorkerPoolSpecs interface{} `field:"required" json:"workerPoolSpecs" yaml:"workerPoolSpecs"`
	// base_output_directory block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#base_output_directory VertexAiCustomJob#base_output_directory}
	BaseOutputDirectory *VertexAiCustomJobJobSpecBaseOutputDirectory `field:"optional" json:"baseOutputDirectory" yaml:"baseOutputDirectory"`
	// Whether you want Vertex AI to enable access to the customized dashboard in training chief container.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#enable_dashboard_access VertexAiCustomJob#enable_dashboard_access}
	EnableDashboardAccess interface{} `field:"optional" json:"enableDashboardAccess" yaml:"enableDashboardAccess"`
	// Whether you want Vertex AI to enable interactive shell access to training containers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#enable_web_access VertexAiCustomJob#enable_web_access}
	EnableWebAccess interface{} `field:"optional" json:"enableWebAccess" yaml:"enableWebAccess"`
	// The Experiment associated with this job. Format: 'projects/{project}/locations/{location}/metadataStores/{metadataStores}/contexts/{experiment-name}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#experiment VertexAiCustomJob#experiment}
	Experiment *string `field:"optional" json:"experiment" yaml:"experiment"`
	// The Experiment Run associated with this job. Format: 'projects/{project}/locations/{location}/metadataStores/{metadataStores}/contexts/{experiment-name}-{experiment-run-name}'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#experiment_run VertexAiCustomJob#experiment_run}
	ExperimentRun *string `field:"optional" json:"experimentRun" yaml:"experimentRun"`
	// The name of the Model resources for which to generate a mapping to artifact URIs.
	//
	// Applicable only to some of the Google-provided custom jobs.
	// Format: 'projects/{project}/locations/{location}/models/{model}'
	// In order to retrieve a specific version of the model, also provide the version ID or version alias.
	// Example: 'projects/{project}/locations/{location}/models/{model}@2' or 'projects/{project}/locations/{location}/models/{model}@golden'
	// If no version ID or alias is specified, the "default" version will be returned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#models VertexAiCustomJob#models}
	Models *[]*string `field:"optional" json:"models" yaml:"models"`
	// The full name of the Compute Engine network to which the Job should be peered.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#network VertexAiCustomJob#network}
	Network *string `field:"optional" json:"network" yaml:"network"`
	// The ID of the PersistentResource in the same Project and Location which to run.
	//
	// If this is specified, the job will be run on existing machines held by the PersistentResource instead of on-demand short-live machines.
	// The network and CMEK configs on the job should be consistent with those on the PersistentResource, otherwise, the job will be rejected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#persistent_resource_id VertexAiCustomJob#persistent_resource_id}
	PersistentResourceId *string `field:"optional" json:"persistentResourceId" yaml:"persistentResourceId"`
	// The ID of the location to store protected artifacts.
	//
	// e.g. us-central1. Populate only when the location is different than CustomJob location.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#protected_artifact_location_id VertexAiCustomJob#protected_artifact_location_id}
	ProtectedArtifactLocationId *string `field:"optional" json:"protectedArtifactLocationId" yaml:"protectedArtifactLocationId"`
	// psc_interface_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#psc_interface_config VertexAiCustomJob#psc_interface_config}
	PscInterfaceConfig *VertexAiCustomJobJobSpecPscInterfaceConfig `field:"optional" json:"pscInterfaceConfig" yaml:"pscInterfaceConfig"`
	// A list of names for the reserved ip ranges under the VPC network that can be used for this job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#reserved_ip_ranges VertexAiCustomJob#reserved_ip_ranges}
	ReservedIpRanges *[]*string `field:"optional" json:"reservedIpRanges" yaml:"reservedIpRanges"`
	// scheduling block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#scheduling VertexAiCustomJob#scheduling}
	Scheduling *VertexAiCustomJobJobSpecScheduling `field:"optional" json:"scheduling" yaml:"scheduling"`
	// Specifies the service account for workload run-as account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#service_account VertexAiCustomJob#service_account}
	ServiceAccount *string `field:"optional" json:"serviceAccount" yaml:"serviceAccount"`
	// The name of a Vertex AI Tensorboard resource to which this CustomJob will upload Tensorboard logs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/vertex_ai_custom_job#tensorboard VertexAiCustomJob#tensorboard}
	Tensorboard *string `field:"optional" json:"tensorboard" yaml:"tensorboard"`
}

