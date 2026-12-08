package artifact

import (
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Paths struct {
	WorkDir string
	Video   string
	Audio   string
	Output  string
	Key     string
	Name    string
}

func Build(dataDir string, jobID string, title string, container string) Paths {
	name := SafeName(title)
	if name == "" {
		name = jobID
	}
	fileName := name + "." + container
	workDir := filepath.Join(dataDir, "jobs", jobID)
	return Paths{
		WorkDir: workDir,
		Video:   filepath.Join(workDir, "video."+container),
		Audio:   filepath.Join(workDir, "audio."+audioExt(container)),
		Output:  filepath.Join(dataDir, "artifacts", jobID, fileName),
		Key:     "artifacts/" + jobID + "/" + fileName,
		Name:    fileName,
	}
}

const maxNameBytes = 150

func SafeName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var builder strings.Builder
	for _, r := range value {
		if builder.Len()+utf8.RuneLen(r) > maxNameBytes {
			break
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) || r == '-' || r == '_' || r == '.' {
			builder.WriteRune(r)
			continue
		}
		if s := builder.String(); s != "" && s[len(s)-1] != '_' {
			builder.WriteByte('_')
		}
	}
	return strings.Trim(builder.String(), "_.")
}

func audioExt(container string) string {
	if container == "webm" {
		return "webm"
	}
	return "m4a"
}
