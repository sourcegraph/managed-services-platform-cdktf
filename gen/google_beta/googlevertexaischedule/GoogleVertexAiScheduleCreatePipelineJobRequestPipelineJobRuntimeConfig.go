package googlevertexaischedule


type GoogleVertexAiScheduleCreatePipelineJobRequestPipelineJobRuntimeConfig struct {
	// A path in a Cloud Storage bucket, which will be treated as the root output directory of the pipeline.
	//
	// It is used by the system to generate the paths of output artifacts. The artifact paths are generated with a sub-path pattern '{job_id}/{task_id}/{output_key}' under the specified output directory. The service account specified in this pipeline must have the 'storage.objects.get' and 'storage.objects.create' permissions for this bucket.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_schedule#gcs_output_directory GoogleVertexAiSchedule#gcs_output_directory}
	GcsOutputDirectory *string `field:"required" json:"gcsOutputDirectory" yaml:"gcsOutputDirectory"`
	// Possible values: PIPELINE_FAILURE_POLICY_FAIL_SLOW PIPELINE_FAILURE_POLICY_FAIL_FAST.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_schedule#failure_policy GoogleVertexAiSchedule#failure_policy}
	FailurePolicy *string `field:"optional" json:"failurePolicy" yaml:"failurePolicy"`
	// The runtime artifacts of the PipelineJob.
	//
	// The key will be the input artifact name and the value would be one of the InputArtifact.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_schedule#input_artifacts GoogleVertexAiSchedule#input_artifacts}
	InputArtifacts *map[string]*string `field:"optional" json:"inputArtifacts" yaml:"inputArtifacts"`
	// The runtime parameters of the PipelineJob.
	//
	// The parameters will be passed into PipelineJob.pipeline_spec to replace the placeholders at runtime. This field is used by pipelines built using 'PipelineJob.pipeline_spec.schema_version' 2.1.0, such as pipelines built using Kubeflow Pipelines SDK 1.9 or higher and the v2 DSL.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google-beta/7.46.2/docs/resources/google_vertex_ai_schedule#parameter_values GoogleVertexAiSchedule#parameter_values}
	ParameterValues *map[string]*string `field:"optional" json:"parameterValues" yaml:"parameterValues"`
}

