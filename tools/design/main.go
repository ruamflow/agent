// Command design copies what the settings page needs from RuamFlow Design: the
// brand theme, the icons it uses and the fonts. Run it after the design changes:
//
//	go run ./tools/design ../design-system
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const out = "internal/settings/web/ds/"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tools/design <design folder>")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "design:", err)
		os.Exit(1)
	}
}

func run(from string) error {
	for _, dir := range []string{"fonts", "icons"} {
		if err := os.MkdirAll(out+dir, 0o755); err != nil {
			return err
		}
	}
	for _, step := range []func(string) error{tokens, icons, fonts} {
		if err := step(from); err != nil {
			return err
		}
	}
	return nil
}

// tokens keeps the shared values and the brand theme, not the other themes.
func tokens(from string) error {
	b, err := os.ReadFile(filepath.Join(from, "tokens.css"))
	if err != nil {
		return err
	}
	var keep []string
	for _, part := range regexp.MustCompile(`(?m)^/\* `).Split(string(b), -1) {
		theme := strings.Contains(part, "[data-palette=") && !strings.HasPrefix(part, "tokens.css")
		if part != "" && (!theme || strings.Contains(part, `[data-palette="ocean"]`)) {
			keep = append(keep, "/* "+part)
		}
	}
	return os.WriteFile(out+"tokens.css", []byte("/* Copied from RuamFlow Design by tools/design. Do not edit. */\n"+strings.Join(keep, "")), 0o644)
}

// icons keeps the ones named in the pages.
func icons(from string) error {
	names := []string{}
	pages, err := filepath.Glob("internal/settings/web/*.*")
	if err != nil {
		return err
	}
	for _, dir := range []string{out + "*.js", "examples/web/*.*"} {
		more, err := filepath.Glob(dir)
		if err != nil {
			return err
		}
		pages = append(pages, more...)
	}
	// Written as icon("print"), icon: "print" or all.svg#print.
	named := regexp.MustCompile(`(?:\bicon(?:\(|: )"|all\.svg#)([a-z][a-z-]*)`)
	for _, p := range pages {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range named.FindAllSubmatch(b, -1) {
			names = append(names, string(m[1]))
		}
	}
	slices.Sort(names)
	names = slices.Compact(names)
	var s strings.Builder
	s.WriteString(`<svg xmlns="http://www.w3.org/2000/svg">` + "\n")
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(from, "assets/icons", n+".svg"))
		if err != nil {
			return err
		}
		svg := strings.TrimSpace(string(b))
		inner := svg[strings.Index(svg, ">")+1 : strings.LastIndex(svg, "</svg>")]
		fmt.Fprintf(&s, `<symbol id="%s" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">%s</symbol>`+"\n", n, inner)
	}
	s.WriteString("</svg>\n")
	if err := copyFile(filepath.Join(from, "node_modules/lucide-react/LICENSE"), out+"icons/LICENSE"); err != nil {
		return err
	}
	return os.WriteFile(out+"icons/all.svg", []byte(s.String()), 0o644)
}

func fonts(from string) error {
	src := filepath.Join(from, "node_modules/@fontsource")
	var s strings.Builder
	s.WriteString("/* Copied from RuamFlow Design by tools/design. Do not edit. */\n")
	for _, f := range []struct{ family, slug, weight string }{
		{"IBM Plex Sans Thai", "ibm-plex-sans-thai", "500"},
		{"IBM Plex Sans Thai", "ibm-plex-sans-thai", "600"},
		{"IBM Plex Sans Thai", "ibm-plex-sans-thai", "700"},
		{"IBM Plex Sans Thai Looped", "ibm-plex-sans-thai-looped", "400"},
		{"IBM Plex Sans Thai Looped", "ibm-plex-sans-thai-looped", "600"},
	} {
		for _, script := range []string{"thai", "latin"} {
			letters := "U+0E01-0E5B, U+200C-200D, U+25CC"
			if script == "latin" {
				letters = "U+0000-00FF, U+0131, U+2000-200B, U+200E-206F, U+20AC, U+2122, U+2212"
			}
			name := f.slug + "-" + script + "-" + f.weight + "-normal.woff2"
			if err := copyFile(filepath.Join(src, f.slug, "files", name), out+"fonts/"+name); err != nil {
				return err
			}
			fmt.Fprintf(&s, "@font-face { font-family: %q; font-weight: %s; font-display: swap; src: url(fonts/%s) format(\"woff2\"); unicode-range: %s; }\n", f.family, f.weight, name, letters)
		}
	}
	if err := copyFile(filepath.Join(src, "ibm-plex-sans-thai/LICENSE"), out+"fonts/LICENSE"); err != nil {
		return err
	}
	return os.WriteFile(out+"fonts.css", []byte(s.String()), 0o644)
}

func copyFile(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, b, 0o644)
}
