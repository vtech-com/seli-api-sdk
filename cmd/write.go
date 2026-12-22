package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

// Values of meta.action.
const (
	actionCreated  = "created"
	actionUpdated  = "updated"
	actionReplaced = "replaced"
	actionDeleted  = "deleted"
	// actionReplayed: an idempotent POST whose key was used before; nothing
	// new was written and .data is the original record.
	actionReplayed = "replayed"
)

// writeMeta is the meta of a write: the tenant fields plus what the call did.
func writeMeta(tenant, source, action string) output.Meta {
	m := itemMeta(tenant, source)
	m.Action = action
	return m
}

// requireUUID exits 5 with INVALID_ID, sending nothing, when value is not a
// UUID. what names the argument or flag in the message.
func requireUUID(what, value string) {
	if !uuidPattern.MatchString(value) {
		fail(api.ErrInvalidID, fmt.Sprintf("%s must be a UUID, got %q", what, value), 400)
	}
}

// requireOptionalUUIDs is requireUUID for a flag that may be absent: an empty
// value means it was not given.
func requireOptionalUUIDs(what string, values ...string) {
	for _, v := range values {
		if v != "" {
			requireUUID(what, v)
		}
	}
}

// requireNonEmpty exits 5 when a free-text code argument is blank.
func requireNonEmpty(what, value string) {
	if strings.TrimSpace(value) == "" {
		failValidation("%s must not be empty", what)
	}
}

// requireYes is the brake on a write that removes access: it exits 5 with
// CONFIRMATION_REQUIRED, sending nothing, unless --yes was passed. There is no
// prompt — the caller is usually an agent with no terminal — so the flag is
// how the caller states that it means it.
func requireYes(yes bool, what string) {
	if !yes {
		fail(api.ErrConfirmationRequired, what+" cannot be undone by the CLI; re-run with --yes to confirm", 400)
	}
}

// readJSONObject reads --from-json: a file path, or "-" for stdin. The
// document must be one JSON object; it is returned compacted, unchanged
// otherwise.
func readJSONObject(source string) json.RawMessage {
	var (
		raw []byte
		err error
	)
	if source == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(source)
	}
	if err != nil {
		failValidation("--from-json: cannot read %s: %v", source, err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		failValidation("--from-json: the document must be one JSON object: %v", err)
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		failValidation("--from-json: %v", err)
	}
	return buf.Bytes()
}

// parseExtraFields turns repeated --extra-field "<label>=<value>" into the
// request's extraFields, splitting on the first "=". Length limits are the
// server's to enforce; a missing "=" or an empty label is refused here.
func parseExtraFields(values []string) []api.ExtraField {
	out := make([]api.ExtraField, 0, len(values))
	for _, v := range values {
		label, value, ok := strings.Cut(v, "=")
		if !ok || strings.TrimSpace(label) == "" {
			failValidation("--extra-field must be <label>=<value>, got %q", v)
		}
		out = append(out, api.ExtraField{Label: label, Value: value})
	}
	return out
}

// sprintfExample fills the %s slots of an output example used on several pages.
func sprintfExample(format string, slots ...any) string {
	return fmt.Sprintf(format, slots...)
}
