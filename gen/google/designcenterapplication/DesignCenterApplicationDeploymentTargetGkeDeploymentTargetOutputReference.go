package designcenterapplication

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google/designcenterapplication/internal"
)

type DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference interface {
	cdktf.ComplexObject
	ClusterSelfLink() *string
	SetClusterSelfLink(val *string)
	ClusterSelfLinkInput() *string
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() *DesignCenterApplicationDeploymentTargetGkeDeploymentTarget
	SetInternalValue(val *DesignCenterApplicationDeploymentTargetGkeDeploymentTarget)
	KubernetesServiceAccount() *string
	SetKubernetesServiceAccount(val *string)
	KubernetesServiceAccountCreation() interface{}
	SetKubernetesServiceAccountCreation(val interface{})
	KubernetesServiceAccountCreationInput() interface{}
	KubernetesServiceAccountInput() *string
	Namespace() *string
	SetNamespace(val *string)
	NamespaceInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktf.IResolvable
	// Experimental.
	InterpolationForAttribute(property *string) cdktf.IResolvable
	ResetKubernetesServiceAccountCreation()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference
type jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ClusterSelfLink() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterSelfLink",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ClusterSelfLinkInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"clusterSelfLinkInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) InternalValue() *DesignCenterApplicationDeploymentTargetGkeDeploymentTarget {
	var returns *DesignCenterApplicationDeploymentTargetGkeDeploymentTarget
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) KubernetesServiceAccount() *string {
	var returns *string
	_jsii_.Get(
		j,
		"kubernetesServiceAccount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) KubernetesServiceAccountCreation() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"kubernetesServiceAccountCreation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) KubernetesServiceAccountCreationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"kubernetesServiceAccountCreationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) KubernetesServiceAccountInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"kubernetesServiceAccountInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) Namespace() *string {
	var returns *string
	_jsii_.Get(
		j,
		"namespace",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) NamespaceInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"namespaceInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference {
	_init_.Initialize()

	if err := validateNewDesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference_Override(d DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google.designCenterApplication.DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetClusterSelfLink(val *string) {
	if err := j.validateSetClusterSelfLinkParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"clusterSelfLink",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetInternalValue(val *DesignCenterApplicationDeploymentTargetGkeDeploymentTarget) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetKubernetesServiceAccount(val *string) {
	if err := j.validateSetKubernetesServiceAccountParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"kubernetesServiceAccount",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetKubernetesServiceAccountCreation(val interface{}) {
	if err := j.validateSetKubernetesServiceAccountCreationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"kubernetesServiceAccountCreation",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetNamespace(val *string) {
	if err := j.validateSetNamespaceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"namespace",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ResetKubernetesServiceAccountCreation() {
	_jsii_.InvokeVoid(
		d,
		"resetKubernetesServiceAccountCreation",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := d.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DesignCenterApplicationDeploymentTargetGkeDeploymentTargetOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

