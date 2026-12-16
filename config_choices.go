package main

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

type configEntry struct {
	line                               int
	label, value, prefix, suffix, desc string
	choices                            []string
	custom, sensitivity                bool
}

var intRange = regexp.MustCompile(`^(-?\d+) to (-?\d+)$`)
var choiceToken = regexp.MustCompile(`^[A-Za-z0-9_+.%/-]+(?: [A-Za-z0-9_+.%/-]+)*$`)

// Extract explicit enumerations, including multiword names, percentages and wrapped comments.
// Reject prose and open-ended numeric ranges rather than inventing choices.
func documentedChoices(desc string) []string {
	i := strings.Index(strings.ToLower(desc), "values:")
	if i < 0 {
		return nil
	}
	s := strings.TrimSpace(desc[i+7:])
	if j := strings.Index(s, ". "); j >= 0 {
		s = s[:j]
	}
	s = strings.TrimSuffix(s, ".")
	parts := strings.Split(s, ",")
	if len(parts) < 2 {
		return nil
	}
	var out []string
	for _, part := range parts {
		v := strings.Join(strings.Fields(part), " ")
		if m := intRange.FindStringSubmatch(v); m != nil {
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if b < a || b-a > 100 {
				return nil
			}
			for n := a; n <= b; n++ {
				out = append(out, strconv.Itoa(n))
			}
			continue
		}
		lower := strings.ToLower(v)
		if !choiceToken.MatchString(v) || strings.Contains(lower, " or ") || strings.Contains(lower, " to ") || strings.Contains(lower, "number") || strings.Contains(lower, "range") || len(strings.Fields(v)) > 3 {
			return nil
		}
		out = append(out, v)
	}
	return out
}

func parseConfig(body, kind string) []configEntry {
	var out []configEntry
	var comments []string
	section := ""
	for i, raw := range strings.Split(body, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, ";") || strings.HasPrefix(t, "#") {
			comments = append(comments, strings.TrimSpace(t[1:]))
			continue
		}
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			section = t
			comments = nil
			continue
		}
		p := strings.Index(line, "=")
		if p < 0 {
			if t != "" {
				comments = nil
			}
			continue
		}
		key := strings.TrimSpace(line[:p])
		if key == "" {
			continue
		}
		rest := line[p+1:]
		end := len(rest)
		if j := strings.Index(rest, ";"); j >= 0 {
			end = j
		}
		val := strings.TrimSpace(rest[:end])
		start := len(rest[:end]) - len(strings.TrimLeft(rest[:end], " \t"))
		stop := start + len(val)
		if stop > end {
			stop = end
		}
		e := configEntry{line: i, label: strings.TrimSpace(section + " " + key), value: val, prefix: line[:p+1] + rest[:start], suffix: rest[stop:], desc: strings.Join(comments, " ")}
		e.choices = documentedChoices(e.desc)

		if kind == "settings.ini" && (key == "hdr" || key == "weather_fix") && (val == "on" || val == "off") && len(e.choices) == 0 {
			e.choices = []string{"on", "off"}
		}
		if kind == "options.ini" && key == "stream_budget" && strings.Contains(e.desc, "6236") && strings.Contains(e.desc, "3977") && strings.Contains(e.desc, "2000") {
			e.choices = []string{"default", "6236", "3977", "2000"}
			e.custom = true
		}
		if kind == "controls.ini" && key == "sensitivity" {
			e.sensitivity = true
		}
		if kind == "options.ini" && key == "frame_rate" && strings.Contains(e.desc, "30, 40, 60") {
			e.choices = []string{"30", "40", "60"}
		}
		if kind == "controls.ini" {
			if key == "profile" && strings.Contains(e.desc, "classic") && strings.Contains(e.desc, "modern") && strings.Contains(e.desc, "custom") {
				e.choices = []string{"classic", "modern", "custom"}
			}
			switch key {
			case "enabled", "invert_y", "wheel_invert", "vehicle_auto_center", "keyboard_driving":
				if val == "0" || val == "1" {
					e.choices = []string{"0", "1"}
				}
			}
		}
		if len(e.choices) > 0 {
			found := false
			for _, v := range e.choices {
				if v == val {
					found = true
				}
			}
			if !found {
				e.choices = append(e.choices, val)
			}
		}
		out = append(out, e)
		comments = nil
	}
	return out
}
func replaceConfig(body string, e configEntry, value string) string {
	if e.line < 0 {
		nl := "\n"
		if strings.Contains(body, "\r\n") {
			nl = "\r\n"
		}
		if body != "" && !strings.HasSuffix(body, "\n") {
			body += nl
		}
		return body + e.prefix + value + e.suffix + nl
	}
	lines := strings.Split(body, "\n")
	cr := ""
	if strings.HasSuffix(lines[e.line], "\r") {
		cr = "\r"
	}
	lines[e.line] = e.prefix + value + e.suffix + cr
	return strings.Join(lines, "\n")
}

func configSection(label string) string {
	if strings.HasPrefix(label, "[") {
		if i := strings.Index(label, "]"); i > 0 {
			return configLabel(label[1:i])
		}
	}
	return "General"
}
func configLabel(label string) string {
	if strings.HasPrefix(label, "[") {
		if i := strings.Index(label, "]"); i >= 0 {
			label = strings.TrimSpace(label[i+1:])
		}
	}
	label = strings.ReplaceAll(label, "_", " ")
	if strings.EqualFold(label, "hdr") {
		return "HDR"
	}
	if len(label) > 0 {
		label = strings.ToUpper(label[:1]) + label[1:]
	}
	return label
}

func choiceLabel(e configEntry, v string) string {
	if len(e.choices) == 2 && e.choices[0] == "0" && e.choices[1] == "1" {
		if v == "0" {
			return "Disabled"
		}
		if v == "1" {
			return "Enabled"
		}
	}
	return v
}

// Append only explicitly edited template entries; existing active entries win.
func mergeControlEntries(body, template string) []configEntry {
	out := parseConfig(body, "controls.ini")
	seen := map[string]bool{}
	for _, e := range out {
		seen[strings.ToLower(e.label)] = true
	}
	for _, e := range parseConfig(template, "controls.ini") {
		if !strings.HasPrefix(e.label, "[") && !seen[strings.ToLower(e.label)] {
			e.line = -1
			out = append(out, e)
			seen[strings.ToLower(e.label)] = true
		}
	}
	return out
}

func validAdvanced(e configEntry, v string) bool {
	if e.sensitivity {
		n, err := strconv.ParseFloat(v, 32)
		return err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) && n >= 0.01
	}
	if e.custom && v != "default" {
		n, err := strconv.ParseUint(v, 10, 32)
		return err == nil && n > 0
	}
	return true
}
