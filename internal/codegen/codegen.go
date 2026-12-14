package codegen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/mastaliyevmm/go-schema-cli/internal/config"
	"github.com/mastaliyevmm/go-schema-cli/internal/manifest"
	"github.com/mastaliyevmm/go-schema-cli/internal/wiring"
)

// Kind represents the type of code artifact to generate.
type Kind string

const (
	KindResource    Kind = "resource"
	KindController  Kind = "controller"
	KindService     Kind = "service"
	KindMiddleware  Kind = "middleware"
	KindDecorator   Kind = "decorator"
	KindFilter      Kind = "filter"
	KindInterceptor Kind = "interceptor"
	KindMapper      Kind = "mapper"
	KindPipe        Kind = "pipe"
	KindPagination  Kind = "pagination"
	KindEntity      Kind = "entity"
	KindResolver    Kind = "resolver"
	KindProto       Kind = "proto"
	KindConsumer    Kind = "consumer"
	KindSchema      Kind = "schema"
)

// NormalizeKind maps aliases (res, ctrl, svc, mw, etc.) to canonical Kind values.
func NormalizeKind(raw string) (Kind, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "resource", "res":
		return KindResource, nil
	case "controller", "ctrl", "handler":
		return KindController, nil
	case "service", "svc":
		return KindService, nil
	case "middleware", "mw", "guard":
		return KindMiddleware, nil
	case "decorator", "dec":
		return KindDecorator, nil
	case "filter", "exc", "exception-handler":
		return KindFilter, nil
	case "interceptor", "int":
		return KindInterceptor, nil
	case "mapper", "map":
		return KindMapper, nil
	case "pipe", "val", "validator":
		return KindPipe, nil
	case "pagination", "page":
		return KindPagination, nil
	case "entity", "ent":
		return KindEntity, nil
	case "resolver", "rsv":
		return KindResolver, nil
	case "proto", "grpc":
		return KindProto, nil
	case "consumer", "sub", "worker":
		return KindConsumer, nil
	case "schema", "zod":
		return KindSchema, nil
	default:
		return "", fmt.Errorf("unsupported generator type %q (supported: res, ctrl, svc, mw, dec, filter, int, map, pipe, page, ent, rsv, proto, consumer, schema)", raw)
	}
}

// Options configures code generation inside an existing project.
type Options struct {
	Dir               string
	Kind              Kind
	Name              string
	FrameworkOverride config.Framework
	WithTests         bool
	NoWire            bool
}

// Result reports what was generated and whether auto-wiring succeeded.
type Result struct {
	Framework    config.Framework
	FilesCreated []string
	Wired        bool
}

type templateData struct {
	Project     config.ProjectConfig
	Style       config.StyleConfig
	Kebab       string
	FileSlug    string
	Pascal      string
	Camel       string
	JavaPackage string
	GoModule    string
}

type artifact struct {
	RelPath string
	Body    string
	IsTest  bool
}

// Generate creates the requested resource/controller/service/middleware in an existing project.
func Generate(opts Options) (*Result, error) {
	if strings.TrimSpace(opts.Name) == "" {
		return nil, fmt.Errorf("name is required")
	}
	absDir, err := filepath.Abs(opts.Dir)
	if err != nil {
		return nil, err
	}

	cfg, _, err := manifest.LoadOrDetect(absDir)
	if err != nil {
		if opts.FrameworkOverride == "" {
			return nil, err
		}
		cfg = &config.ProjectConfig{
			ProjectName: filepath.Base(absDir),
			OutputDir:   absDir,
			Framework:   opts.FrameworkOverride,
		}
		cfg.ApplyDefaults()
	} else if opts.FrameworkOverride != "" {
		cfg.Framework = opts.FrameworkOverride
	}

	data := templateData{
		Project:     *cfg,
		Style:       cfg.Style,
		Kebab:       config.ToKebabCase(opts.Name),
		FileSlug:    config.FormatName(opts.Name, cfg.Style.Naming),
		Pascal:      config.ToPascalCase(opts.Name),
		Camel:       config.ToCamelCase(opts.Name),
		JavaPackage: cfg.JavaPackage,
		GoModule:    cfg.GoModule,
	}

	var artifacts []artifact
	switch cfg.Framework {
	case config.FrameworkNestJS:
		artifacts, err = nestArtifacts(opts.Kind, data)
	case config.FrameworkExpress:
		artifacts, err = expressArtifacts(opts.Kind, data)
	case config.FrameworkGo:
		artifacts, err = goArtifacts(opts.Kind, data)
	case config.FrameworkSpringBoot:
		artifacts, err = springArtifacts(opts.Kind, data)
	default:
		return nil, fmt.Errorf("unsupported framework %q", cfg.Framework)
	}
	if err != nil {
		return nil, err
	}

	created := make([]string, 0, len(artifacts))
	for _, a := range artifacts {
		if a.IsTest && !opts.WithTests {
			continue
		}
		rendered, err := execTmpl(a.Body, data)
		if err != nil {
			return nil, fmt.Errorf("render %s: %w", a.RelPath, err)
		}
		dest := filepath.Join(absDir, filepath.FromSlash(a.RelPath))
		if _, err := os.Stat(dest); err == nil {
			return nil, fmt.Errorf("file already exists: %s", a.RelPath)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dest, []byte(rendered), 0o644); err != nil {
			return nil, err
		}
		created = append(created, a.RelPath)
	}

	wired := false
	if opts.Kind == KindResource && !opts.NoWire {
		wired, err = wiring.WireResource(absDir, cfg, opts.Name)
		if err != nil {
			return nil, fmt.Errorf("auto-wire %s: %w", opts.Name, err)
		}
	}

	return &Result{
		Framework:    cfg.Framework,
		FilesCreated: created,
		Wired:        wired,
	}, nil
}

func execTmpl(src string, data templateData) (string, error) {
	t, err := template.New("gen").Parse(src)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
