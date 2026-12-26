package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

var vendorPatterns = []struct {
	vendor   string
	patterns []*regexp.Regexp
}{
	{"huawei", []*regexp.Regexp{regexp.MustCompile(`(?i)\bhuawei\b`), regexp.MustCompile(`(?i)versatile\s+routing\s+platform`), regexp.MustCompile(`(?i)\bvrp\s*\(r\)`)}},
	{"h3c", []*regexp.Regexp{regexp.MustCompile(`(?i)\bh3c\b`), regexp.MustCompile(`(?i)\bcomware\b`)}},
	{"zte", []*regexp.Regexp{regexp.MustCompile(`(?i)\bzte\b`), regexp.MustCompile(`(?i)\bzxr10\b`)}},
	{"ruijie", []*regexp.Regexp{regexp.MustCompile(`(?i)\bruijie\b`), regexp.MustCompile(`(?i)\brgos\b`)}},
	{"dptech", []*regexp.Regexp{regexp.MustCompile(`(?i)\bdptech\b`)}},
}

// detectVendors returns the vendors evidenced by the raw response text.
func detectVendors(raw string) []string {
	found := make([]string, 0, 2)
	for _, entry := range vendorPatterns {
		for _, pattern := range entry.patterns {
			if pattern.MatchString(raw) {
				found = append(found, entry.vendor)
				break
			}
		}
	}
	return found
}

var (
	reExplicitModel    = regexp.MustCompile(`(?im)^[ \t]*(?:product[ \t]+name|device[ \t]+model|model[ \t]+name|model|system[ \t]+description)[ \t]*[:：=][ \t]*([^\r\n]+?)[ \t]*$`)
	reExplicitFamily   = regexp.MustCompile(`(?im)^[ \t]*product[ \t]+family[ \t]*[:：=][ \t]*([A-Za-z0-9][A-Za-z0-9 _\-/]{0,31})[ \t]*$`)
	reExplicitSoftware = regexp.MustCompile(`(?im)^[ \t]*(?:system[ \t]+)?(?:software|firmware)[ \t]+version[ \t]*[:：=][ \t]*([^\r\n]+?)[ \t]*$`)
	reExplicitPatch    = regexp.MustCompile(`(?im)^[ \t]*patch(?:[ \t]+(?:version|level|id))?[ \t]*[:：=][ \t]*([A-Za-z0-9][A-Za-z0-9._()\-]{0,63})[ \t]*$`)
	reSerial           = regexp.MustCompile(`(?im)^[ \t]*(?:serial(?:[ \t]+(?:number|no\.?))?|esn|sn)[ \t]*[:：=][ \t]*([A-Za-z0-9][A-Za-z0-9._\-/]{1,63})[ \t]*$`)
	reExplicitRole     = regexp.MustCompile(`(?im)^[ \t]*(?:device[ \t]+)?role[ \t]*[:：=][ \t]*([A-Za-z][A-Za-z0-9_\-]{0,31})[ \t]*$`)
	reHuaweiVRP        = regexp.MustCompile(`(?i)\bVRP\s*\(R\)\s*software,\s*Version\s+([A-Za-z0-9][A-Za-z0-9._()\-]{0,63})`)
	reHuaweiUptime     = regexp.MustCompile(`(?im)^[ \t]*HUAWEI[ \t]+(.+?)[ \t]+uptime[ \t]+is\b`)
	reH3CComware       = regexp.MustCompile(`(?i)\bComware\s+Software,\s*Version\s+([A-Za-z0-9][A-Za-z0-9._()\-]{0,63})`)
	reH3CRelease       = regexp.MustCompile(`(?i)\bComware\s+Software,\s*Version\s+[^,\r\n]+,\s*Release\s+([A-Za-z0-9][A-Za-z0-9._\-]{0,63})`)
	reH3CUptime        = regexp.MustCompile(`(?im)^[ \t]*H3C[ \t]+(.+?)[ \t]+uptime[ \t]+is\b`)
	reZTESoftware      = regexp.MustCompile(`(?i)\bSoftware,\s*Version\s+([A-Za-z0-9][A-Za-z0-9._()\-]{0,63})`)
	reZTEModel         = regexp.MustCompile(`(?im)^[ \t]*(ZXR10[ \t]+.+?)[ \t]+Software,\s*Version\b`)
	reRuijieRGOS       = regexp.MustCompile(`(?i)\bRGOS\s+Software,\s*Version\s+(?:RGOS[ \t]+)?([A-Za-z0-9][A-Za-z0-9._()\-]{0,63})`)
	reDptechModelLine  = regexp.MustCompile(`(?im)^[ \t]*DPtech[ \t]+([^\r\n]+?)[ \t]*$`)
	reModelAllowed     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._()+\- ]{0,63}$`)
	reVersionAllowed   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._()+\-/]{0,63}$`)
	reIPv4             = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
	reFamilyAllowed    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _\-/]{0,31}$`)
)

var vendorWords = map[string]bool{"huawei": true, "h3c": true, "hp": true, "zte": true, "ruijie": true, "dptech": true}
var roleWords = map[string]bool{
	"routing": true, "switch": true, "router": true, "firewall": true, "gateway": true,
	"ips": true, "waf": true, "antiddos": true, "anti-ddos": true, "next": true,
	"generation": true, "series": true, "security": true,
}

func cleanModel(text string) string {
	text = strings.TrimSpace(text)
	lower := strings.ToLower(text)
	if index := strings.Index(lower, " uptime"); index >= 0 {
		text = text[:index]
	}
	fields := strings.Fields(text)
	for len(fields) > 0 && vendorWords[strings.ToLower(fields[0])] {
		fields = fields[1:]
	}
	for len(fields) > 0 {
		last := strings.ToLower(strings.Trim(fields[len(fields)-1], ",.;"))
		if !roleWords[last] {
			break
		}
		fields = fields[:len(fields)-1]
	}
	model := strings.TrimSpace(strings.Join(fields, " "))
	if model == "" || !reModelAllowed.MatchString(model) || reIPv4.MatchString(model) || strings.Contains(model, "@") {
		return "unknown"
	}
	return model
}

func cleanVersionToken(text string) string {
	token := strings.TrimSpace(text)
	if len(token) > 0 && strings.HasPrefix(strings.ToUpper(token), "RGOS ") {
		token = strings.TrimSpace(token[len("RGOS "):])
	}
	if !reVersionAllowed.MatchString(token) {
		return "unknown"
	}
	return token
}

func cleanPatchToken(text string) string {
	token := strings.TrimSpace(text)
	if !reVersionAllowed.MatchString(token) {
		return "unknown"
	}
	return token
}

func cleanFamily(text string) string {
	value := strings.TrimSpace(text)
	if !reFamilyAllowed.MatchString(value) {
		return "unknown"
	}
	return value
}

func normalizeRoleToken(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "switch", "routing-switch", "routingswitch", "l2-switch", "l3-switch", "l2switch", "l3switch":
		return "switch"
	case "router", "routing", "routing-router":
		return "router"
	case "firewall", "fw", "security-gateway":
		return "firewall"
	case "ips", "intrusion-prevention", "intrusionprevention", "intrusion-prevention-system":
		return "ips"
	case "waf", "web-application-firewall":
		return "waf"
	case "anti_ddos", "anti-ddos", "antiddos", "anti-ddos-system", "ddos":
		return "anti_ddos"
	}
	return "unknown"
}

func serialDigest(serial string) string {
	sum := sha256.Sum256([]byte("net-serial|" + serial))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func firstSubmatch(pattern *regexp.Regexp, raw string) string {
	match := pattern.FindStringSubmatch(raw)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func unknownIdentity() identity {
	return identity{Vendor: "unknown", ProductFamily: "unknown", Model: "unknown", SoftwareVersion: "unknown", Role: "unknown"}
}

func parseOneIdentity(vendor, raw string) identity {
	result := unknownIdentity()
	result.Vendor = vendor

	var modelText string
	if value := firstSubmatch(reExplicitModel, raw); value != "" {
		modelText = value
	} else {
		switch vendor {
		case "huawei":
			modelText = firstSubmatch(reHuaweiUptime, raw)
		case "h3c":
			modelText = firstSubmatch(reH3CUptime, raw)
		case "zte":
			modelText = firstSubmatch(reZTEModel, raw)
		case "ruijie":
			modelText = ""
		case "dptech":
			modelText = firstSubmatch(reDptechModelLine, raw)
		}
	}
	if model := cleanModel(modelText); model != "unknown" {
		result.Model = model
	}

	var versionText string
	if value := firstSubmatch(reExplicitSoftware, raw); value != "" {
		versionText = cleanVersionToken(value)
	} else {
		switch vendor {
		case "huawei":
			versionText = cleanVersionToken(firstSubmatch(reHuaweiVRP, raw))
		case "h3c":
			versionText = cleanVersionToken(firstSubmatch(reH3CComware, raw))
		case "zte":
			versionText = cleanVersionToken(firstSubmatch(reZTESoftware, raw))
		case "ruijie":
			versionText = cleanVersionToken(firstSubmatch(reRuijieRGOS, raw))
		}
	}
	if versionText != "" {
		result.SoftwareVersion = versionText
	}

	if value := firstSubmatch(reExplicitPatch, raw); value != "" {
		result.Patch = cleanPatchToken(value)
	} else if vendor == "h3c" {
		if value := firstSubmatch(reH3CRelease, raw); value != "" {
			result.Patch = cleanPatchToken(value)
		}
	}

	if familyText := firstSubmatch(reExplicitFamily, raw); familyText != "" {
		if family := cleanFamily(familyText); family != "unknown" {
			result.ProductFamily = family
		}
	}

	if serial := firstSubmatch(reSerial, raw); serial != "" {
		result.SerialDigest = serialDigest(serial)
	}

	if role := normalizeRoleToken(firstSubmatch(reExplicitRole, raw)); role != "unknown" {
		result.Role = role
	}
	return result
}

func mergeIdentity(left, right identity) identity {
	mergeString := func(current, incoming string) string {
		if (current == "" || current == "unknown") && incoming != "" && incoming != "unknown" {
			return incoming
		}
		return current
	}
	left.Vendor = mergeString(left.Vendor, right.Vendor)
	left.ProductFamily = mergeString(left.ProductFamily, right.ProductFamily)
	left.Model = mergeString(left.Model, right.Model)
	left.SoftwareVersion = mergeString(left.SoftwareVersion, right.SoftwareVersion)
	left.Patch = mergeString(left.Patch, right.Patch)
	left.Role = mergeString(left.Role, right.Role)
	if left.SerialDigest == "" {
		left.SerialDigest = right.SerialDigest
	}
	return left
}

// parseIdentity merges only explicitly labelled identity fields from version
// responses. product_family and role are never inferred from model prefixes,
// product descriptions, copyright text or other free-form response content;
// when no explicit Product Family/Role field is present they stay "unknown".
func parseIdentity(vendor string, raws []string) identity {
	result := unknownIdentity()
	result.Vendor = vendor
	for _, raw := range raws {
		result = mergeIdentity(result, parseOneIdentity(vendor, raw))
	}
	return result
}

func slugPart(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "unknown"
	}
	if len(out) > 48 {
		out = strings.TrimRight(out[:48], "-")
		if out == "" {
			return "unknown"
		}
	}
	return out
}

func shortHash(domain, value string, hexChars int) string {
	sum := sha256.Sum256([]byte(domain + "|" + value))
	encoded := hex.EncodeToString(sum[:])
	if hexChars <= 0 || hexChars > len(encoded) {
		return encoded
	}
	return encoded[:hexChars]
}

func deviceID(id identity) string {
	value := "net_device:" + slugPart(id.Vendor) + ":" + slugPart(id.Model)
	if id.SerialDigest != "" {
		digest := strings.TrimPrefix(id.SerialDigest, "sha256:")
		if len(digest) >= 12 {
			value += ":" + digest[:12]
		}
	}
	return value
}
