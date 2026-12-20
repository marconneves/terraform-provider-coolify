package application_common

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// OneOf validates that a string attribute is one of the given values.
func OneOf(values ...string) validator.String {
	return oneOfValidator{values: values}
}

type oneOfValidator struct {
	values []string
}

func (v oneOfValidator) Description(ctx context.Context) string {
	return fmt.Sprintf("value must be one of: %s", strings.Join(v.values, ", "))
}

func (v oneOfValidator) MarkdownDescription(ctx context.Context) string {
	quoted := make([]string, len(v.values))
	for i, value := range v.values {
		quoted[i] = "`" + value + "`"
	}
	return "value must be one of: " + strings.Join(quoted, ", ")
}

func (v oneOfValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	value := req.ConfigValue.ValueString()
	for _, allowed := range v.values {
		if value == allowed {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Value",
		fmt.Sprintf("%q is not valid: %s.", value, v.Description(ctx)))
}

// Duration validates that a string attribute is a positive Go duration
// such as "90s", "15m" or "1h30m".
func Duration() validator.String {
	return durationValidator{}
}

type durationValidator struct{}

func (durationValidator) Description(ctx context.Context) string {
	return "value must be a positive duration such as `90s`, `15m` or `1h30m`"
}

func (v durationValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v durationValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	d, err := time.ParseDuration(req.ConfigValue.ValueString())
	if err != nil || d <= 0 {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Value",
			fmt.Sprintf("%q is not valid: %s.", req.ConfigValue.ValueString(), v.Description(ctx)))
	}
}
