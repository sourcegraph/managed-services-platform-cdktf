package cloudrunv2instance


type CloudRunV2InstanceContainersStartupProbeTcpSocket struct {
	// Optional.
	//
	// Port number to access on the container. Must be in the range 1 to 65535. If not specified, defaults to the exposed port of the container, which is the value of container.ports[0].containerPort.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/cloud_run_v2_instance#port CloudRunV2Instance#port}
	Port *float64 `field:"optional" json:"port" yaml:"port"`
}

