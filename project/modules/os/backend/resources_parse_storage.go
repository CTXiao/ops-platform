package backend

import (
	"encoding/json"
	"regexp"
	"strings"
)

var (
	deviceTypeRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)
	fsTypeRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]{0,31}$`)
	lvmNameRe    = regexp.MustCompile(`^[A-Za-z0-9._+:/@-]{1,128}$`)
)

func parseLsblk(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	data := &LSBLKData{ByType: map[string]int{}, FilesystemTypes: map[string]int{}}
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		pairs, ok := parseLsblkPairs(line)
		if !ok {
			malformed = true
			continue
		}
		name := strings.TrimSpace(pairs["NAME"])
		deviceType := strings.ToLower(strings.TrimSpace(pairs["TYPE"]))
		if name == "" || !deviceTypeRe.MatchString(deviceType) {
			malformed = true
			continue
		}
		data.Total++
		data.ByType[deviceType]++
		switch deviceType {
		case "disk":
			data.Disks++
		case "part":
			data.Partitions++
		case "lvm":
			data.LVMDevices++
		case "crypt":
			data.CryptDevices++
		case "loop":
			data.LoopDevices++
		default:
			data.OtherDevices++
		}
		filesystem := strings.ToLower(strings.TrimSpace(pairs["FSTYPE"]))
		if filesystem != "" && filesystem != "-" {
			if !fsTypeRe.MatchString(filesystem) {
				malformed = true
			} else {
				data.WithFilesystem++
				data.FilesystemTypes[filesystem]++
			}
		}
		mountpoint := strings.TrimSpace(pairs["MOUNTPOINT"])
		if mountpoint == "" {
			mountpoint = strings.TrimSpace(pairs["MOUNTPOINTS"])
		}
		if mountpoint != "" && mountpoint != "-" {
			data.Mounted++
		}
	}
	if data.Total == 0 {
		if malformed {
			return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
		}
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	if malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	return parseResult{State: resourceStatusOK, Data: data}
}

func parseLsblkPairs(line string) (map[string]string, bool) {
	out := map[string]string{}
	rest := strings.TrimSpace(line)
	for rest != "" {
		eq := strings.IndexByte(rest, '=')
		if eq <= 0 || eq > 64 {
			return nil, false
		}
		key := rest[:eq]
		for index := 0; index < len(key); index++ {
			ch := key[index]
			if !((ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
				return nil, false
			}
		}
		rest = rest[eq+1:]
		if len(rest) == 0 || rest[0] != '"' {
			return nil, false
		}
		rest = rest[1:]
		var value strings.Builder
		closed := false
		index := 0
		for index < len(rest) {
			ch := rest[index]
			if ch == '\\' {
				if index+1 >= len(rest) {
					return nil, false
				}
				next := rest[index+1]
				switch next {
				case '\\', '"':
					value.WriteByte(next)
					index += 2
				case 'x':
					if index+3 >= len(rest) {
						return nil, false
					}
					high, highOK := hexDigit(rest[index+2])
					low, lowOK := hexDigit(rest[index+3])
					if !highOK || !lowOK {
						return nil, false
					}
					value.WriteByte(high<<4 | low)
					index += 4
				case 'n':
					value.WriteByte('\n')
					index += 2
				case 't':
					value.WriteByte('\t')
					index += 2
				default:
					value.WriteByte(next)
					index += 2
				}
				continue
			}
			if ch == '"' {
				rest = rest[index+1:]
				closed = true
				break
			}
			value.WriteByte(ch)
			index++
		}
		if !closed {
			return nil, false
		}
		out[key] = value.String()
		rest = strings.TrimLeft(rest, " \t")
	}
	return out, true
}

func hexDigit(ch byte) (byte, bool) {
	switch {
	case ch >= '0' && ch <= '9':
		return ch - '0', true
	case ch >= 'a' && ch <= 'f':
		return ch - 'a' + 10, true
	case ch >= 'A' && ch <= 'F':
		return ch - 'A' + 10, true
	}
	return 0, false
}

func parseLVM(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	var envelope struct {
		Report []map[string]json.RawMessage `json:"report"`
	}
	if err := json.Unmarshal([]byte(text), &envelope); err != nil {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
	}
	if len(envelope.Report) == 0 {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
	}
	presentPV, presentVG, presentLV := false, false, false
	malformed := false
	var pv, vg, lv, pvWithoutVG int
	type pvRow struct {
		PVName string `json:"pv_name"`
		VGName string `json:"vg_name"`
	}
	type vgRow struct {
		VGName string `json:"vg_name"`
	}
	type lvRow struct {
		LVName string `json:"lv_name"`
	}
	for _, report := range envelope.Report {
		if raw, ok := report["pv"]; ok {
			presentPV = true
			var rows []pvRow
			if err := json.Unmarshal(raw, &rows); err != nil {
				malformed = true
				continue
			}
			for _, row := range rows {
				if !lvmNameRe.MatchString(row.PVName) {
					malformed = true
					continue
				}
				pv++
				if strings.TrimSpace(row.VGName) == "" {
					pvWithoutVG++
				} else if !lvmNameRe.MatchString(strings.TrimSpace(row.VGName)) {
					malformed = true
				}
			}
		}
		if raw, ok := report["vg"]; ok {
			presentVG = true
			var rows []vgRow
			if err := json.Unmarshal(raw, &rows); err != nil {
				malformed = true
				continue
			}
			for _, row := range rows {
				if !lvmNameRe.MatchString(row.VGName) {
					malformed = true
					continue
				}
				vg++
			}
		}
		if raw, ok := report["lv"]; ok {
			presentLV = true
			var rows []lvRow
			if err := json.Unmarshal(raw, &rows); err != nil {
				malformed = true
				continue
			}
			for _, row := range rows {
				if !lvmNameRe.MatchString(row.LVName) {
					malformed = true
					continue
				}
				lv++
			}
		}
	}
	data := &LVMData{PV: pv, VG: vg, LV: lv, PVWithoutVG: pvWithoutVG}
	switch {
	case malformed:
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	case !presentPV || !presentVG || !presentLV:
		return parseResult{State: resourceStatusPartial, Reason: "missing_fields", Data: data}
	default:
		return parseResult{State: resourceStatusOK, Data: data}
	}
}

func parseDf(text string) parseResult {
	if strings.TrimSpace(text) == "" {
		return parseResult{State: resourceStatusUnknown, Reason: "empty_output"}
	}
	data := &DFData{ByType: map[string]int{}}
	headerSeen := false
	malformed := false
	for _, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if !headerSeen {
			if len(fields) >= 2 && strings.EqualFold(fields[0], "Filesystem") && strings.EqualFold(fields[1], "Type") {
				headerSeen = true
				continue
			}
			malformed = true
			continue
		}
		if len(fields) < 7 {
			malformed = true
			continue
		}
		filesystemType := strings.ToLower(fields[1])
		if !fsTypeRe.MatchString(filesystemType) ||
			!isDigits(fields[2]) || !isDigits(fields[3]) || !isDigits(fields[4]) {
			malformed = true
			continue
		}
		capacity := fields[5]
		if capacity != "-" && !validCapacity(capacity) {
			malformed = true
			continue
		}
		if strings.Join(fields[6:], " ") == "" {
			malformed = true
			continue
		}
		data.Total++
		data.ByType[filesystemType]++
		data.Mounted++
	}
	if !headerSeen {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output"}
	}
	if data.Total == 0 && malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	if malformed {
		return parseResult{State: resourceStatusMalformed, Reason: "malformed_output", Data: data}
	}
	return parseResult{State: resourceStatusOK, Data: data}
}

func validCapacity(value string) bool {
	if !strings.HasSuffix(value, "%") {
		return false
	}
	return isDigits(strings.TrimSuffix(value, "%"))
}
