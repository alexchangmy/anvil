package validation

import (
	"encoding/json"
	"github.com/alexchangmy/anvil/decimal"
	"github.com/alexchangmy/anvil/i18n"
	"strings"
)

type builtinMessage struct {
	id       RuleID
	text     string
	argument string
	kind     i18n.ParameterKind
	one      string
}

// Private immutable definitions are shared by execution, catalog registration
// and exported recipe metadata. Constructors contain no duplicate message text.
var builtinMessages = [...]builtinMessage{
	{"anvil.decimal_positive", "{{attribute}} must be strictly positive.", "", "", ""},
	{"anvil.positive", "{{attribute}} must be strictly positive and finite.", "", "", ""},
	{"anvil.absent", "{{attribute}} must not be supplied.", "", "", ""},
	{"anvil.accepted", "{{attribute}} must be accepted.", "", "", ""},
	{"anvil.after", "{{attribute}} must be after {{other}}.", "other", "text", ""},
	{"anvil.after_now", "{{attribute}} must be in the future.", "", "", ""},
	{"anvil.after_or_equal", "{{attribute}} must be at or after {{other}}.", "other", "text", ""},
	{"anvil.after_or_equal_today", "{{attribute}} must be today or later.", "", "", ""},
	{"anvil.after_today", "{{attribute}} must be after today.", "", "", ""},
	{"anvil.alpha", "{{attribute}} must contain only letters.", "", "", ""},
	{"anvil.alpha_dash", "{{attribute}} must contain only letters, numbers, dashes and underscores.", "", "", ""},
	{"anvil.alpha_numeric", "{{attribute}} must contain only letters and numbers.", "", "", ""},
	{"anvil.ascii", "{{attribute}} must contain only ASCII characters.", "", "", ""},
	{"anvil.before", "{{attribute}} must be before {{other}}.", "other", "text", ""},
	{"anvil.before_now", "{{attribute}} must be in the past.", "", "", ""},
	{"anvil.before_or_equal", "{{attribute}} must be at or before {{other}}.", "other", "text", ""},
	{"anvil.before_or_equal_now", "{{attribute}} must not be in the future.", "", "", ""},
	{"anvil.before_or_equal_today", "{{attribute}} must be today or earlier.", "", "", ""},
	{"anvil.before_today", "{{attribute}} must be before today.", "", "", ""},
	{"anvil.contains", "{{attribute}} must contain the required text.", "", "", ""},
	{"anvil.contains_items", "{{attribute}} is missing required items.", "", "", ""},
	{"anvil.date", "{{attribute}} must be a date.", "", "", ""},
	{"anvil.date_format", "{{attribute}} must match the format {{format}}.", "format", "text", ""},
	{"anvil.datetime", "{{attribute}} must be a date and time with an offset.", "", "", ""},
	{"anvil.decimal_max", "{{attribute}} must be at most {{max}}.", "max", "text", ""},
	{"anvil.decimal_min", "{{attribute}} must be at least {{min}}.", "min", "text", ""},
	{"anvil.decimal_places", "{{attribute}} must have at most {{places}} decimal places.", "places", "number", "{{attribute}} must have at most {{places}} decimal place."},
	{"anvil.declined", "{{attribute}} must be declined.", "", "", ""},
	{"anvil.different", "{{attribute}} must differ from {{other}}.", "other", "text", ""},
	{"anvil.digits", "{{attribute}} must contain only digits.", "", "", ""},
	{"anvil.distinct", "{{attribute}} must contain distinct values.", "", "", ""},
	{"anvil.distinct_by", "{{attribute}} must contain distinct item keys.", "", "", ""},
	{"anvil.doesnt_contain", "{{attribute}} contains prohibited text.", "", "", ""},
	{"anvil.doesnt_end_with", "{{attribute}} has a prohibited suffix.", "", "", ""},
	{"anvil.doesnt_start_with", "{{attribute}} has a prohibited prefix.", "", "", ""},
	{"anvil.email", "{{attribute}} must be an email address.", "", "", ""},
	{"anvil.empty", "{{attribute}} must be empty.", "", "", ""},
	{"anvil.ends_with", "{{attribute}} has an invalid suffix.", "", "", ""},
	{"anvil.enum", "{{attribute}} is not a declared enum value.", "", "", ""},
	{"anvil.excludes_items", "{{attribute}} contains prohibited items.", "", "", ""},
	{"anvil.exists", "{{attribute}} has an invalid selection.", "", "", ""},
	{"anvil.exists_all", "{{attribute}} contains an invalid selection.", "", "", ""},
	{"anvil.file_content_types", "{{attribute}} has an unsupported content type.", "", "", ""},
	{"anvil.file_extensions", "{{attribute}} has an unsupported filename extension.", "", "", ""},
	{"anvil.file_kinds", "{{attribute}} has an unsupported file kind.", "", "", ""},
	{"anvil.file_max_size", "{{attribute}} must contain at most {{bytes}} bytes.", "bytes", "number", "{{attribute}} must contain at most {{bytes}} byte."},
	{"anvil.file_min_size", "{{attribute}} must contain at least {{bytes}} bytes.", "bytes", "number", "{{attribute}} must contain at least {{bytes}} byte."},
	{"anvil.file_present", "{{attribute}} must contain an uploaded file.", "", "", ""},
	{"anvil.greater_or_equal", "{{attribute}} must be greater than or equal to {{other}}.", "other", "text", ""},
	{"anvil.greater_than", "{{attribute}} must be greater than {{other}}.", "other", "text", ""},
	{"anvil.hex_color", "{{attribute}} must be a hexadecimal color.", "", "", ""},
	{"anvil.image_dimensions", "{{attribute}} has invalid image dimensions.", "", "", ""},
	{"anvil.image_kinds", "{{attribute}} has an unsupported image kind or dimensions.", "", "", ""},
	{"anvil.ip", "{{attribute}} must be an IP address.", "", "", ""},
	{"anvil.ipv4", "{{attribute}} must be an IPv4 address.", "", "", ""},
	{"anvil.ipv6", "{{attribute}} must be an IPv6 address.", "", "", ""},
	{"anvil.json", "{{attribute}} must contain valid JSON.", "", "", ""},
	{"anvil.less_or_equal", "{{attribute}} must be less than or equal to {{other}}.", "other", "text", ""},
	{"anvil.less_than", "{{attribute}} must be less than {{other}}.", "other", "text", ""},
	{"anvil.local_datetime", "{{attribute}} must be a local date and time.", "", "", ""},
	{"anvil.lowercase", "{{attribute}} must be lowercase.", "", "", ""},
	{"anvil.mac_address", "{{attribute}} must be a MAC address.", "", "", ""},
	{"anvil.matches", "{{attribute}} has an invalid format.", "", "", ""},
	{"anvil.max", "{{attribute}} must be at most {{max}}.", "max", "text", ""},
	{"anvil.max_bytes", "{{attribute}} must contain at most {{max}} bytes.", "max", "number", "{{attribute}} must contain at most {{max}} byte."},
	{"anvil.max_items", "{{attribute}} must contain at most {{max}} items.", "max", "number", "{{attribute}} must contain at most {{max}} item."},
	{"anvil.max_length", "{{attribute}} must contain at most {{max}} characters.", "max", "number", "{{attribute}} must contain at most {{max}} character."},
	{"anvil.min", "{{attribute}} must be at least {{min}}.", "min", "text", ""},
	{"anvil.min_items", "{{attribute}} must contain at least {{min}} items.", "min", "number", "{{attribute}} must contain at least {{min}} item."},
	{"anvil.min_length", "{{attribute}} must contain at least {{min}} characters.", "min", "number", "{{attribute}} must contain at least {{min}} character."},
	{"anvil.multiple_of", "{{attribute}} must be a multiple of {{divisor}}.", "divisor", "text", ""},
	{"anvil.non_blank", "{{attribute}} must not be blank.", "", "", ""},
	{"anvil.non_empty", "{{attribute}} must not be empty.", "", "", ""},
	{"anvil.not_matches", "{{attribute}} has a prohibited format.", "", "", ""},
	{"anvil.not_nil", "{{attribute}} must not be null.", "", "", ""},
	{"anvil.not_null", "{{attribute}} must not be null.", "", "", ""},
	{"anvil.not_one_of", "{{attribute}} is a prohibited value.", "", "", ""},
	{"anvil.one_of", "{{attribute}} is not an allowed value.", "", "", ""},
	{"anvil.password", "{{attribute}} does not meet the password requirements.", "", "", ""},
	{"anvil.present", "{{attribute}} must be supplied.", "", "", ""},
	{"anvil.prohibited", "{{attribute}} must be omitted or empty.", "", "", ""},
	{"anvil.required", "{{attribute}} must be supplied and must not be empty.", "", "", ""},
	{"anvil.same", "{{attribute}} must match {{other}}.", "other", "text", ""},
	{"anvil.starts_with", "{{attribute}} has an invalid prefix.", "", "", ""},
	{"anvil.supported_locale", "{{attribute}} is not a supported locale.", "", "", ""},
	{"anvil.time", "{{attribute}} must be a time.", "", "", ""},
	{"anvil.timezone", "{{attribute}} must be a valid timezone.", "", "", ""},
	{"anvil.ulid", "{{attribute}} must be a ULID.", "", "", ""},
	{"anvil.unique", "{{attribute}} is already in use.", "", "", ""},
	{"anvil.unique_all", "{{attribute}} contains a value that is already in use.", "", "", ""},
	{"anvil.uppercase", "{{attribute}} must be uppercase.", "", "", ""},
	{"anvil.url", "{{attribute}} must be an absolute HTTP or HTTPS URL.", "", "", ""},
	{"anvil.uuid", "{{attribute}} must be a UUID.", "", "", ""},
}

func (m builtinMessage) definition() i18n.MessageDefinition {
	d := i18n.MessageDefinition{Key: i18n.MessageKey("validation." + strings.TrimPrefix(string(m.id), "anvil.")), Parameters: []i18n.Parameter{{Name: "attribute", Kind: i18n.TextParameter}}}
	if m.argument != "" {
		d.Parameters = append(d.Parameters, i18n.Parameter{Name: m.argument, Kind: m.kind})
	}
	if m.one != "" {
		d.Plural = m.argument
		d.Kind = i18n.Cardinal
	}
	return d
}

// MessageDefinitions registers every built-in rule's translation signature.
// The returned values are owned snapshots. English fallback text is retained
// by the rule even when English is not an enabled catalog/request locale.
func MessageDefinitions() []i18n.MessageDefinition {
	result := make([]i18n.MessageDefinition, 0, len(builtinMessages))
	for _, m := range builtinMessages {
		result = append(result, m.definition())
	}
	return result
}

func builtinPrepared(spec Spec) (i18n.PreparedMessage, error) {
	for _, m := range builtinMessages {
		if m.id != spec.ID {
			continue
		}
		args := map[string]i18n.Argument{"attribute": i18n.Text("This field")}
		if m.argument != "" {
			text := ""
			name := m.argument
			if name == "other" {
				name = "value"
				text = "the related field"
			}
			for _, p := range spec.Parameters {
				if p.Name != name {
					continue
				}
				text = string(p.Value)
				if len(text) > 0 && text[0] == '"' {
					if err := json.Unmarshal(p.Value, &text); err != nil {
						return i18n.PreparedMessage{}, err
					}
				}
			}
			if m.kind == i18n.NumberParameter {
				number, err := decimal.Parse(text)
				if err != nil {
					return i18n.PreparedMessage{}, err
				}
				args[m.argument] = i18n.Number(number)
			} else {
				args[m.argument] = i18n.Text(text)
			}
		}
		fallback := i18n.Template{Text: m.text}
		if m.one != "" {
			fallback = i18n.Template{Forms: map[i18n.PluralForm]string{i18n.One: m.one, i18n.Other: m.text}}
		}
		return i18n.PrepareMessage(m.definition(), args, fallback)
	}
	return i18n.PreparedMessage{}, invalid("unknown built-in validation message")
}
