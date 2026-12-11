package googlecestoolset

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/jsii"

	"github.com/hashicorp/terraform-cdk-go/cdktf"
	"github.com/sourcegraph/managed-services-platform-cdktf/gen/google_beta/googlecestoolset/internal"
)

type GoogleCesToolsetConnectorToolsetAuthConfigOutputReference interface {
	cdktf.ComplexObject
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
	InternalValue() *GoogleCesToolsetConnectorToolsetAuthConfig
	SetInternalValue(val *GoogleCesToolsetConnectorToolsetAuthConfig)
	Oauth2AuthCodeConfig() GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfigOutputReference
	Oauth2AuthCodeConfigInput() *GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfig
	Oauth2JwtBearerConfig() GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfigOutputReference
	Oauth2JwtBearerConfigInput() *GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfig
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
	PutOauth2AuthCodeConfig(value *GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfig)
	PutOauth2JwtBearerConfig(value *GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfig)
	ResetOauth2AuthCodeConfig()
	ResetOauth2JwtBearerConfig()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for GoogleCesToolsetConnectorToolsetAuthConfigOutputReference
type jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) InternalValue() *GoogleCesToolsetConnectorToolsetAuthConfig {
	var returns *GoogleCesToolsetConnectorToolsetAuthConfig
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) Oauth2AuthCodeConfig() GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfigOutputReference {
	var returns GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfigOutputReference
	_jsii_.Get(
		j,
		"oauth2AuthCodeConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) Oauth2AuthCodeConfigInput() *GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfig {
	var returns *GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfig
	_jsii_.Get(
		j,
		"oauth2AuthCodeConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) Oauth2JwtBearerConfig() GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfigOutputReference {
	var returns GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfigOutputReference
	_jsii_.Get(
		j,
		"oauth2JwtBearerConfig",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) Oauth2JwtBearerConfigInput() *GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfig {
	var returns *GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfig
	_jsii_.Get(
		j,
		"oauth2JwtBearerConfigInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewGoogleCesToolsetConnectorToolsetAuthConfigOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) GoogleCesToolsetConnectorToolsetAuthConfigOutputReference {
	_init_.Initialize()

	if err := validateNewGoogleCesToolsetConnectorToolsetAuthConfigOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference{}

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleCesToolset.GoogleCesToolsetConnectorToolsetAuthConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewGoogleCesToolsetConnectorToolsetAuthConfigOutputReference_Override(g GoogleCesToolsetConnectorToolsetAuthConfigOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktf/provider-google_beta.googleCesToolset.GoogleCesToolsetConnectorToolsetAuthConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		g,
	)
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference)SetInternalValue(val *GoogleCesToolsetConnectorToolsetAuthConfig) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := g.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		g,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := g.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := g.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		g,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := g.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		g,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := g.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		g,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := g.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		g,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := g.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		g,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := g.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		g,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := g.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		g,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := g.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		g,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) PutOauth2AuthCodeConfig(value *GoogleCesToolsetConnectorToolsetAuthConfigOauth2AuthCodeConfig) {
	if err := g.validatePutOauth2AuthCodeConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putOauth2AuthCodeConfig",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) PutOauth2JwtBearerConfig(value *GoogleCesToolsetConnectorToolsetAuthConfigOauth2JwtBearerConfig) {
	if err := g.validatePutOauth2JwtBearerConfigParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		g,
		"putOauth2JwtBearerConfig",
		[]interface{}{value},
	)
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) ResetOauth2AuthCodeConfig() {
	_jsii_.InvokeVoid(
		g,
		"resetOauth2AuthCodeConfig",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) ResetOauth2JwtBearerConfig() {
	_jsii_.InvokeVoid(
		g,
		"resetOauth2JwtBearerConfig",
		nil, // no parameters
	)
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := g.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		g,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (g *jsiiProxy_GoogleCesToolsetConnectorToolsetAuthConfigOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		g,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

