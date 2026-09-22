package provider

import "github.com/hashicorp/terraform-plugin-framework/types"

// optString / optInt turn a nullable API field into a Terraform value: absent stays
// null, so a Read does not invent "" or 0 where the API said nothing — that difference
// is what decides whether an imported resource plans clean or plans a replacement.
func optString(v *string) types.String {
	if v == nil || *v == "" {
		return types.StringNull()
	}
	return types.StringValue(*v)
}

func optInt(v *int64) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*v)
}
