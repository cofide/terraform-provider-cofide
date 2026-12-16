package v1alpha1

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = (*AttestationPolicyResource)(nil)

func ResourceSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages a Cofide Connect attestation policy. Attestation policies define how workloads are identified and what SPIFFE IDs they receive. Exactly one of `kubernetes`, `static`, or `tpm_node` must be configured.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The ID of the attestation policy.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the attestation policy.",
				Required:    true,
			},
			"org_id": schema.StringAttribute{
				Description: "The ID of the organization. Read-only: derived from the trust zone that owns this attestation policy.",
				Computed:    true,
			},
			"trust_zone_id": schema.StringAttribute{
				Description: "The ID of the trust zone that owns this attestation policy. The policy grants identities directly within this trust zone, and the policy's organization is derived from the trust zone.",
				Required:    true,
			},
			"federations": schema.ListNestedAttribute{
				Description: "The federated trust zones which will be visible to workloads matching this policy.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"trust_zone_id": schema.StringAttribute{
							Description: "The ID of the federated trust zone.",
							Required:    true,
						},
					},
				},
			},
			"kubernetes": schema.SingleNestedAttribute{
				Description: "The configuration of the Kubernetes attestation policy.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"namespace_selector": schema.SingleNestedAttribute{
						Description: "The configuration of the namespace selector for the Kubernetes attestation policy.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"match_labels": schema.MapAttribute{
								Description: "The list of labels to match for the namespace selector.",
								Optional:    true,
								ElementType: tftypes.StringType,
							},
							"match_expressions": schema.ListNestedAttribute{
								Description: "The list of match expressions for the namespace selector.",
								Optional:    true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"key": schema.StringAttribute{
											Description: "The key of the match expression.",
											Required:    true,
										},
										"operator": schema.StringAttribute{
											Description: "The operator for the label match expression. Valid values: `In`, `NotIn`, `Exists`, `DoesNotExist`. `In` and `NotIn` require `values`; `Exists` and `DoesNotExist` must have no `values`.",
											Required:    true,
											Validators: []validator.String{
												stringvalidator.OneOf("In", "NotIn", "Exists", "DoesNotExist"),
											},
										},
										"values": schema.ListAttribute{
											Description: "The values of the match expression.",
											Optional:    true,
											ElementType: tftypes.StringType,
										},
									},
								},
							},
						},
					},
					"pod_selector": schema.SingleNestedAttribute{
						Description: "The configuration of the pod selector for the Kubernetes attestation policy.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"match_labels": schema.MapAttribute{
								Description: "The list of labels to match for the pod selector.",
								Optional:    true,
								ElementType: tftypes.StringType,
							},
							"match_expressions": schema.ListNestedAttribute{
								Description: "The list of match expressions for the pod selector.",
								Optional:    true,
								NestedObject: schema.NestedAttributeObject{
									Attributes: map[string]schema.Attribute{
										"key": schema.StringAttribute{
											Description: "The key of the match expression.",
											Required:    true,
										},
										"operator": schema.StringAttribute{
											Description: "The operator for the label match expression. Valid values: `In`, `NotIn`, `Exists`, `DoesNotExist`. `In` and `NotIn` require `values`; `Exists` and `DoesNotExist` must have no `values`.",
											Required:    true,
											Validators: []validator.String{
												stringvalidator.OneOf("In", "NotIn", "Exists", "DoesNotExist"),
											},
										},
										"values": schema.ListAttribute{
											Description: "The values of the match expression.",
											Optional:    true,
											ElementType: tftypes.StringType,
										},
									},
								},
							},
						},
					},
					"dns_name_templates": schema.ListAttribute{
						Description: "Templates for the DNS names of the identities issued by the Kubernetes attestation policy, one DNS name per template. Each is a Go template (e.g. `{{ .PodMeta.Namespace }}.svc.example.org`) that can use `{{ .ClusterName }}`, `{{ .PodMeta.Namespace }}`, `{{ .PodSpec.ServiceAccountName }}`, `{{ index .PodMeta.Labels \"key\" }}` and `{{ index .PodMeta.Annotations \"key\" }}`. Each rendered DNS name must be valid.",
						Optional:    true,
						ElementType: tftypes.StringType,
					},
					"spiffe_id_path_template": schema.StringAttribute{
						Description: "The SPIFFE ID path template for the Kubernetes attestation policy.",
						Optional:    true,
					},
					"selectors": schema.ListNestedAttribute{
						Description: "Additional workload selectors that a workload must have attested to be issued an identity by this policy. They are added to the selectors derived from `namespace_selector` and `pod_selector`.",
						Optional:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: "The selector type (e.g. `k8s` for Kubernetes workload selectors).",
									Required:    true,
								},
								"value": schema.StringAttribute{
									Description: "The selector value. Format depends on type (e.g. `container-image:docker.io/example/web:v1` for `k8s`).",
									Required:    true,
								},
							},
						},
					},
				},
			},
			"static": schema.SingleNestedAttribute{
				Description: "The configuration of the static attestation policy.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"spiffe_id_path": schema.StringAttribute{
						Description: "The SPIFFE ID path assigned to workloads matching this policy (e.g. `ns/default/sa/my-service-account`).",
						Required:    true,
					},
					"parent_id_path": schema.StringAttribute{
						Description: "The SPIFFE ID path of the parent node for workloads matching this policy.",
						Required:    true,
					},
					"selectors": schema.ListNestedAttribute{
						Description: "The list of selectors for the static attestation policy.",
						Required:    true,
						NestedObject: schema.NestedAttributeObject{
							Attributes: map[string]schema.Attribute{
								"type": schema.StringAttribute{
									Description: "The selector type (e.g. `k8s` for Kubernetes workload selectors).",
									Required:    true,
								},
								"value": schema.StringAttribute{
									Description: "The selector value. Format depends on type (e.g. `ns:default` or `sa:my-service-account` for `k8s`).",
									Required:    true,
								},
							},
						},
					},
					"dns_names": schema.ListAttribute{
						Description: "The list of DNS names for the static attestation policy.",
						Optional:    true,
						ElementType: tftypes.StringType,
					},
					"store_svid": schema.BoolAttribute{
						Description: "When true, indicates to SPIRE agents that the x509 SVID should be stored in the svidstore (if an svidstore agent plugin is enabled). Defaults to false.",
						Optional:    true,
						Computed:    true,
					},
				},
			},
			"tpm_node": schema.SingleNestedAttribute{
				Description: "The configuration of the TPM node attestation policy.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"attestation": schema.SingleNestedAttribute{
						Description: "The TPM attestation configuration.",
						Required:    true,
						Attributes: map[string]schema.Attribute{
							"ek_hash": schema.StringAttribute{
								Description: "The SHA-256 hash of the TPM Endorsement Key (EK) certificate, in lowercase hexadecimal format.",
								Required:    true,
							},
						},
					},
					"selector_values": schema.ListAttribute{
						Description: "The list of selector values for the TPM node attestation policy.",
						Optional:    true,
						ElementType: tftypes.StringType,
					},
				},
			},
		},
	}
}

func (a *AttestationPolicyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = ResourceSchema(ctx)
}

func (a *AttestationPolicyResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.ExactlyOneOf(
			path.MatchRoot("kubernetes"),
			path.MatchRoot("static"),
			path.MatchRoot("tpm_node"),
		),
	}
}
