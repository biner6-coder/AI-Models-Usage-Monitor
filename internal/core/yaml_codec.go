package core

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// MarshalConfigYAML serializes AppConfig into clean, human-readable config.yaml with zero external dependencies.
func MarshalConfigYAML(cfg AppConfig) []byte {
	var b strings.Builder
	b.WriteString("# AI Models Usage Monitor v" + AppVersion + " Configuration\n")
	b.WriteString("# You can edit settings in the app or modify this YAML file directly.\n\n")

	writeKV := func(k, v string) {
		b.WriteString(k)
		b.WriteString(": ")
		b.WriteString(v)
		b.WriteByte('\n')
	}

	writeKV("language", yamlQuote(cfg.Language))
	writeKV("theme_mode", yamlQuote(cfg.ThemeMode))
	writeKV("onboarding_completed", strconv.FormatBool(cfg.OnboardingCompleted))
	writeKV("show_taskbar_overlay", strconv.FormatBool(cfg.ShowTaskbarOverlay))
	writeKV("show_weekly", strconv.FormatBool(cfg.ShowWeekly))
	writeKV("show_five_hours", strconv.FormatBool(cfg.ShowFiveHours))
	writeKV("show_refresh_time", strconv.FormatBool(cfg.ShowRefreshTime))
	writeKV("show_single_model_label", strconv.FormatBool(cfg.ShowSingleModelLabel))
	writeKV("keep_english_labels", strconv.FormatBool(cfg.KeepEnglishLabels))
	writeKV("taskbar_preset", yamlQuote(cfg.TaskbarPreset))
	writeKV("taskbar_font_family", yamlQuote(cfg.TaskbarFontFamily))
	writeKV("taskbar_font_size_pt", strconv.FormatFloat(cfg.TaskbarFontSizePt, 'f', 1, 64))
	writeKV("taskbar_line_gap_px", strconv.Itoa(cfg.TaskbarLineGapPx))
	writeKV("taskbar_offset_x", strconv.Itoa(cfg.TaskbarOffsetX))
	writeKV("adjacent_widget_gap", strconv.Itoa(cfg.AdjacentWidgetGap))
	writeKV("model_column_gap", strconv.Itoa(cfg.ModelColumnGap))
	writeKV("refresh_interval_sec", strconv.Itoa(cfg.RefreshIntervalSec))
	writeKV("auto_start", strconv.FormatBool(cfg.AutoStart))

	b.WriteString("\nmodels:\n")
	for _, m := range cfg.Models {
		b.WriteString("  - id: " + yamlQuote(m.ID) + "\n")
		b.WriteString("    platform: " + yamlQuote(m.Platform) + "\n")
		b.WriteString("    display_name: " + yamlQuote(m.DisplayName) + "\n")
		b.WriteString("    short_label: " + yamlQuote(m.ShortLabel) + "\n")
		b.WriteString("    enabled: " + strconv.FormatBool(m.Enabled) + "\n")
		b.WriteString("    source_mode: " + yamlQuote(m.SourceMode) + "\n")
		b.WriteString("    custom_path: " + yamlQuote(m.CustomPath) + "\n")
		b.WriteString("    manual_weekly_pct: " + strconv.FormatFloat(m.ManualWeeklyPct, 'f', 1, 64) + "\n")
		b.WriteString("    manual_five_hour_pct: " + strconv.FormatFloat(m.ManualFiveHourPct, 'f', 1, 64) + "\n")
		b.WriteString("    weekly_reset_unix: " + strconv.FormatInt(m.WeeklyResetUnix, 10) + "\n")
		b.WriteString("    five_hour_reset_unix: " + strconv.FormatInt(m.FiveHourResetUnix, 10) + "\n")
	}
	return []byte(b.String())
}

func yamlQuote(s string) string {
	if s == "" {
		return `""`
	}
	needsQuote := strings.ContainsAny(s, ":#[]{}&*!|>'\"%@`") || strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ")
	if !needsQuote {
		return s
	}
	escaped := strings.ReplaceAll(s, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func yamlUnquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		inner := s[1 : len(s)-1]
		inner = strings.ReplaceAll(inner, `\"`, `"`)
		inner = strings.ReplaceAll(inner, `\\`, `\`)
		return inner
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}
	return s
}

func stripYAMLComment(line string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
		} else if ch == '"' && !inSingle && (i == 0 || line[i-1] != '\\') {
			inDouble = !inDouble
		} else if ch == '#' && !inSingle && !inDouble {
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return strings.TrimRight(line[:i], " \t")
			}
		}
	}
	return line
}

func splitYAMLKV(s string) (string, string, bool) {
	idx := strings.IndexByte(s, ':')
	if idx <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(s[:idx])
	val := strings.TrimSpace(s[idx+1:])
	return key, val, true
}

// UnmarshalConfigYAML parses config.yaml into an AppConfig initialized with defaults.
func UnmarshalConfigYAML(data []byte, out *AppConfig) error {
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	inModels := false
	var curModel *ModelConfig
	var parsedModels []ModelConfig

	flushModel := func() {
		if curModel != nil && curModel.ID != "" {
			parsedModels = append(parsedModels, *curModel)
		}
		curModel = nil
	}

	for sc.Scan() {
		raw := strings.TrimRight(sc.Text(), "\r\n")
		line := stripYAMLComment(raw)
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if trimmed == "models:" {
			inModels = true
			continue
		}

		// Top-level key (no leading space) exits models section
		if inModels && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && !strings.HasPrefix(trimmed, "-") {
			flushModel()
			inModels = false
		}

		if !inModels {
			k, v, ok := splitYAMLKV(trimmed)
			if !ok {
				continue
			}
			u := yamlUnquote(v)
			switch k {
			case "language":
				out.Language = u
			case "theme_mode":
				out.ThemeMode = u
			case "onboarding_completed":
				if b, err := strconv.ParseBool(u); err == nil {
					out.OnboardingCompleted = b
				}
			case "show_taskbar_overlay":
				if b, err := strconv.ParseBool(u); err == nil {
					out.ShowTaskbarOverlay = b
				}
			case "show_weekly":
				if b, err := strconv.ParseBool(u); err == nil {
					out.ShowWeekly = b
				}
			case "show_five_hours":
				if b, err := strconv.ParseBool(u); err == nil {
					out.ShowFiveHours = b
				}
			case "show_refresh_time":
				if b, err := strconv.ParseBool(u); err == nil {
					out.ShowRefreshTime = b
				}
			case "show_single_model_label":
				if b, err := strconv.ParseBool(u); err == nil {
					out.ShowSingleModelLabel = b
				}
			case "keep_english_labels":
				if b, err := strconv.ParseBool(u); err == nil {
					out.KeepEnglishLabels = b
				}
			case "taskbar_preset":
				out.TaskbarPreset = u
			case "taskbar_font_family":
				out.TaskbarFontFamily = u
			case "taskbar_font_size_pt":
				if f, err := strconv.ParseFloat(u, 64); err == nil {
					out.TaskbarFontSizePt = f
				}
			case "taskbar_line_gap_px":
				if n, err := strconv.Atoi(u); err == nil {
					out.TaskbarLineGapPx = n
				}
			case "taskbar_offset_x":
				if n, err := strconv.Atoi(u); err == nil {
					out.TaskbarOffsetX = n
				}
			case "adjacent_widget_gap":
				if n, err := strconv.Atoi(u); err == nil {
					out.AdjacentWidgetGap = n
				}
			case "model_column_gap":
				if n, err := strconv.Atoi(u); err == nil {
					out.ModelColumnGap = n
				}
			case "refresh_interval_sec":
				if n, err := strconv.Atoi(u); err == nil {
					out.RefreshIntervalSec = n
				}
			case "auto_start":
				if b, err := strconv.ParseBool(u); err == nil {
					out.AutoStart = b
				}
			}
			continue
		}

		// Inside models: list
		itemText := trimmed
		if strings.HasPrefix(itemText, "- ") || itemText == "-" {
			flushModel()
			curModel = &ModelConfig{SourceMode: SourceModeAuto}
			itemText = strings.TrimSpace(strings.TrimPrefix(itemText, "-"))
			if itemText == "" {
				continue
			}
		}
		if curModel == nil {
			continue
		}
		k, v, ok := splitYAMLKV(itemText)
		if !ok {
			continue
		}
		u := yamlUnquote(v)
		switch k {
		case "id":
			curModel.ID = u
		case "platform":
			curModel.Platform = u
		case "display_name":
			curModel.DisplayName = u
		case "short_label":
			curModel.ShortLabel = u
		case "enabled":
			if b, err := strconv.ParseBool(u); err == nil {
				curModel.Enabled = b
			}
		case "source_mode":
			curModel.SourceMode = u
		case "custom_path":
			curModel.CustomPath = u
		case "manual_weekly_pct":
			if f, err := strconv.ParseFloat(u, 64); err == nil {
				curModel.ManualWeeklyPct = f
			}
		case "manual_five_hour_pct":
			if f, err := strconv.ParseFloat(u, 64); err == nil {
				curModel.ManualFiveHourPct = f
			}
		case "weekly_reset_unix":
			if n, err := strconv.ParseInt(u, 10, 64); err == nil {
				curModel.WeeklyResetUnix = n
			}
		case "five_hour_reset_unix":
			if n, err := strconv.ParseInt(u, 10, 64); err == nil {
				curModel.FiveHourResetUnix = n
			}
		}
	}
	flushModel()

	if err := sc.Err(); err != nil {
		return fmt.Errorf("scan config.yaml: %w", err)
	}
	if len(parsedModels) > 0 {
		out.Models = parsedModels
	}
	return nil
}
