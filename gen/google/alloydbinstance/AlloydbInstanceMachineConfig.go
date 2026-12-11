package alloydbinstance


type AlloydbInstanceMachineConfig struct {
	// The number of CPUs in the VM instance.
	//
	// For read pool instances, this
	// value is applied to the instances in the pool and is not replaced by
	// a fixed default.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/alloydb_instance#cpu_count AlloydbInstance#cpu_count}
	CpuCount *float64 `field:"optional" json:"cpuCount" yaml:"cpuCount"`
	// Machine type of the VM instance. E.g. "n2-highmem-4", "n2-highmem-8", "c4a-highmem-4-lssd". 'cpu_count' must match the number of vCPUs in the machine type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs/resources/alloydb_instance#machine_type AlloydbInstance#machine_type}
	MachineType *string `field:"optional" json:"machineType" yaml:"machineType"`
}

