package morpheus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generalContext returns a ProjectContext with IsMicroservice=false for general-project tests.
func generalContext() *ProjectContext {
	ctx := testProjectContext()
	ctx.IsMicroservice = false
	ctx.ProjectType = "general"
	ctx.HasJWT = false
	ctx.HasInternalKey = false
	ctx.HasHMAC = false
	ctx.HasInboundWebhooks = false
	ctx.HasRabbitMQ = false
	return ctx
}

// nodeProjectContext returns a ProjectContext for a Node.js microservice (IsMicroservice=true, IsNode=true).
func nodeProjectContext() *ProjectContext {
	ctx := testProjectContext()
	ctx.Tech = "node"
	ctx.IsGo = false
	ctx.IsNode = true
	ctx.NodeArchitecture = "4-layer"
	return ctx
}

// generalNodeContext returns a ProjectContext for a general Node.js project.
func generalNodeContext() *ProjectContext {
	ctx := nodeProjectContext()
	ctx.IsMicroservice = false
	ctx.ProjectType = "general"
	ctx.HasJWT = false
	ctx.HasInternalKey = false
	ctx.HasHMAC = false
	ctx.HasInboundWebhooks = false
	ctx.HasRabbitMQ = false
	return ctx
}

// renderAndRead generates all morp files to a temp dir and returns the content of the
// given relative path. It fails the test immediately if generation or reading fails.
func renderAndRead(t *testing.T, ctx *ProjectContext, rel string) string {
	t.Helper()
	dir := t.TempDir()
	_, err := GenerateMorpheusFiles(ctx, dir)
	if err != nil {
		t.Fatalf("GenerateMorpheusFiles failed: %v", err)
	}
	content, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatalf("could not read %s: %v", rel, err)
	}
	return string(content)
}

func TestGenerateMorpheusFiles_Microservice_DeveloperPrompt(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".autonomous/prompts/developer.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"zerolog", "zerolog logging library"},
		{"chi/v5", "chi/v5 router"},
		{"bun:", "Bun ORM struct tag"},
		{"Google Wire", "Google Wire DI"},
		{"Go Patterns (microservice stack)", "microservice stack heading"},
		{"Dockerfile.api", "NEVER recreate Dockerfile.api rule"},
		{"Bun ORM", "Bun ORM in architecture section"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice developer prompt missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_DeveloperPrompt(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".autonomous/prompts/developer.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"zerolog", "zerolog"},
		{"chi/v5", "chi/v5"},
		{"Google Wire", "Google Wire"},
		{"Go Patterns (microservice stack)", "microservice stack heading"},
		{"Dockerfile.api", "NEVER recreate Dockerfile.api"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general developer prompt should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Go Patterns (project-specific)", "project-specific patterns heading"},
		{"fmt.Errorf", "generic error wrapping rule"},
		{"standard logger", "generic logging rule"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general developer prompt missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_ReviewerPrompt(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".autonomous/prompts/reviewer.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"microservice stack", "microservice stack section heading"},
		{"zerolog", "zerolog check in section 2"},
		{"Ginkgo", "Ginkgo test framework check"},
		{"Gomock", "Gomock interface mocking check"},
		{"Bun ORM", "Bun ORM in architecture section"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice reviewer prompt missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_ReviewerPrompt(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".autonomous/prompts/reviewer.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"microservice stack", "microservice stack heading"},
		{"zerolog", "zerolog"},
		{"Ginkgo", "Ginkgo"},
		{"Gomock", "Gomock"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general reviewer prompt should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"project-specific", "project-specific patterns heading"},
		{"Test framework matches project convention", "generic test framework guidance"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general reviewer prompt missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_TesterPrompt(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".autonomous/prompts/tester.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Ginkgo", "Ginkgo test framework"},
		{"gomock", "gomock mocking library"},
		{"Ginkgo/Gomega", "Ginkgo/Gomega in title"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice tester prompt missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_TesterPrompt(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".autonomous/prompts/tester.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"Ginkgo", "Ginkgo"},
		{"Gomock", "Gomock"},
		{"gomock", "gomock"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general tester prompt should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	hasTestSuite := strings.Contains(content, "test suite")
	hasTestConventions := strings.Contains(content, "testing conventions")
	if !hasTestSuite && !hasTestConventions {
		t.Error("general tester prompt should contain generic guidance ('test suite' or 'testing conventions')")
	}
}

func TestGenerateMorpheusFiles_Microservice_GoServiceRules(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/rules/go-service.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"zerolog", "zerolog logging standard"},
		{"4-layer strict", "4-layer strict architecture"},
		{"UUID primary keys", "UUID primary keys rule"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice go-service rules missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_GoServiceRules(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/rules/go-service.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"zerolog", "zerolog"},
		{"UUID primary keys", "UUID primary keys"},
		{"chi", "chi router"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general go-service rules should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"CLAUDE.md", "CLAUDE.md reference for generic rules"},
		{"fmt.Errorf", "general Go error wrapping rule"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general go-service rules missing %s: expected to find %q", tc.label, tc.substr)
		}
	}

	if strings.Contains(content, "{{ ") {
		t.Error("general go-service rules contains unrendered template tag {{ ")
	}

	if !strings.Contains(content, "github.com/0merUfuk/test-service") {
		t.Errorf("go-service rules missing rendered module path: expected github.com/0merUfuk/test-service")
	}
}

func TestGenerateMorpheusFiles_Microservice_AgentReviewer(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/agents/reviewer.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"zerolog", "zerolog logging check"},
		{"Bun struct", "Bun struct tags check"},
		{"Viper", "Viper config check"},
		{"Wire DI", "Wire DI check"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice agent reviewer missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_AgentReviewer(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/agents/reviewer.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"zerolog", "zerolog"},
		{"Bun struct", "Bun struct tags"},
		{"Viper", "Viper"},
		{"Wire DI", "Wire DI"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general agent reviewer should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_AgentTester(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/agents/tester.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Ginkgo", "Ginkgo test framework"},
		{"gomock", "gomock mocking library"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice agent tester missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_AgentTester(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/agents/tester.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"Ginkgo", "Ginkgo"},
		{"gomock", "gomock"},
		{"GinkgoT", "GinkgoT() controller helper"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general agent tester should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	if !strings.Contains(content, "CLAUDE.md") {
		t.Error("general agent tester should reference CLAUDE.md for project conventions")
	}
}

// TestInfraCompose_ServiceScoped verifies that docker-compose.infra.yml uses
// service-scoped names and the service key 'rabbitmq' in RABBITMQ_URL.
func TestInfraCompose_ServiceScoped(t *testing.T) {
	for _, tc := range []struct {
		name string
		ctx  *ProjectContext
	}{
		{"microservice", testProjectContext()},
		{"general", func() *ProjectContext {
			c := generalContext()
			c.HasRabbitMQ = true
			return c
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := renderAndRead(t, tc.ctx, "docker-compose.infra.yml")

			if strings.Contains(content, "test-service-rabbitmq:5672") {
				t.Errorf("%s docker-compose.infra.yml RABBITMQ_URL must use service key 'rabbitmq', not container name", tc.name)
			}

			mustContain := []struct {
				substr string
				label  string
			}{
				{"DATABASE_USER: test-service", "service-scoped database user"},
				{"test-service_db", "service-scoped database name"},
				{"RABBITMQ_URL: amqp://test-service:dev_password@rabbitmq:5672/", "RABBITMQ_URL with service key hostname"},
			}
			for _, check := range mustContain {
				if !strings.Contains(content, check.substr) {
					t.Errorf("%s docker-compose.infra.yml missing %s: expected to find %q", tc.name, check.label, check.substr)
				}
			}
		})
	}
}

// TestNoOpinionatedToolsOutsideConditionals is a regression guard: reads the raw .tmpl source files
// and asserts that opinionated Go stack tool names only appear inside {{ if .IsMicroservice }} blocks.
func TestNoOpinionatedToolsOutsideConditionals(t *testing.T) {
	templatePaths := []string{
		"templates/go/.autonomous/prompts/developer.md.tmpl",
		"templates/go/.autonomous/prompts/reviewer.md.tmpl",
		"templates/go/.autonomous/prompts/tester.md.tmpl",
		"templates/go/.claude/rules/go-service.md.tmpl",
		"templates/shared/prompts/reviewer.md.tmpl",
		"templates/shared/prompts/tester.md.tmpl",
		"templates/shared/prompts/developer.md.tmpl",
		"templates/shared/prompts/manager.md.tmpl",
		"templates/shared/prompts/strategist.md.tmpl",
		"templates/shared/prompts/skills/dep-audit.md.tmpl",
		"templates/shared/prompts/skills/security-scan.md.tmpl",
	}

	microserviceOnlyTerms := []string{
		"zerolog",
		"chi/v5",
		"chi v5",
		"wire ./cmd",
		"Wire DI",
		"Wire providers",
		"Ginkgo",
		"Gomock",
		"gomock",
		"Viper",
		"Bun ORM",
		"Bun struct",
	}

	for _, tmplPath := range templatePaths {
		data, err := morpheusFS.ReadFile(tmplPath)
		if err != nil {
			t.Errorf("could not read embedded template %s: %v", tmplPath, err)
			continue
		}
		assertMicroserviceTermsInConditionals(t, tmplPath, string(data), microserviceOnlyTerms)
	}
}

func TestGenerateMorpheusFiles_General_TaskDecisions(t *testing.T) {
	content := renderAndRead(t, generalContext(), "tasks/DECISIONS.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"uptrace/bun", "Bun ORM"},
		{"Google Wire", "Google Wire DI"},
		{"zerolog", "zerolog"},
		{"Ginkgo", "Ginkgo"},
		{"New Relic", "New Relic"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general tasks/DECISIONS.md should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Add your rationale here", "generic rationale placeholder"},
		{"Architecture Pattern", "generic architecture decision"},
		{"Entity Design", "generic entity design decision"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general tasks/DECISIONS.md missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_TaskDecisions(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), "tasks/DECISIONS.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"uptrace/bun", "Bun ORM ADR"},
		{"Google Wire", "Google Wire DI ADR"},
		{"test-service_db", "service-scoped database"},
		{"zerolog", "zerolog logging"},
		{"Ginkgo", "Ginkgo testing framework"},
		{"New Relic", "New Relic observability"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice tasks/DECISIONS.md missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_GoAgentDeveloper(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/agents/developer.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"chi v5", "chi v5 router reference"},
		{"Bun ORM", "Bun ORM reference"},
		{"Google Wire", "Google Wire DI reference"},
		{"zerolog", "zerolog logging reference"},
		{"Ginkgo/Gomega", "Ginkgo/Gomega testing reference"},
		{"wire ./cmd", "wire generate command"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice Go developer agent missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_GoAgentDeveloper(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/agents/developer.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"chi v5", "chi v5"},
		{"Bun ORM", "Bun ORM"},
		{"Google Wire", "Google Wire"},
		{"zerolog", "zerolog"},
		{"Ginkgo/Gomega", "Ginkgo/Gomega"},
		{"wire ./cmd", "wire generate command"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general Go developer agent should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"project conventions", "generic project conventions fallback"},
		{"ORM/query layer", "generic ORM reference"},
		{"project's logging library", "generic logging reference"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general Go developer agent missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_GoAgentManager(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/agents/manager.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"chi/Bun/Wire patterns", "microservice stack reference in team table"},
		{"Ginkgo/Gomega tests", "Ginkgo/Gomega in tester description"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice Go manager agent missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_GoAgentManager(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/agents/manager.md")

	if strings.Contains(content, "chi/Bun/Wire patterns") {
		t.Error("general Go manager agent should NOT contain chi/Bun/Wire patterns")
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"implements features and fixes bugs", "generic developer description"},
		{"Writes tests, validates implementations", "generic tester description"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general Go manager agent missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_WithFeatures_GoAgentSecurityReviewer(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/agents/security-reviewer.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Service-specific checks", "service-specific checks heading"},
		{"JWT validation on all protected endpoints", "JWT check (HasJWT=true)"},
		{"RabbitMQ connection strings", "RabbitMQ credential check (HasRabbitMQ=true)"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("Go security-reviewer missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_NoFeatures_GoAgentSecurityReviewer(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/agents/security-reviewer.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"Service-specific checks", "service-specific checks heading"},
		{"JWT validation on all protected endpoints", "JWT check when HasJWT=false"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("Go security-reviewer without features should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"OWASP Top 10", "OWASP Top 10 table"},
		{"Investigation Protocol", "investigation protocol section"},
		{"SECURITY_APPROVED", "verdict format"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("Go security-reviewer missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_GoAgentStrategist(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), ".claude/agents/strategist.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Bun ORM", "Bun ORM in tech stack"},
		{"Wire DI", "Wire DI in tech stack"},
		{"zerolog", "zerolog in tech stack"},
		{"Ginkgo/Gomega", "Ginkgo/Gomega in tech stack"},
		{"PostgreSQL via Bun ORM", "PostgreSQL via Bun ORM"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice Go strategist missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_GoAgentStrategist(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/agents/strategist.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"Bun ORM", "Bun ORM"},
		{"Wire DI", "Wire DI"},
		{"zerolog", "zerolog"},
		{"Ginkgo/Gomega", "Ginkgo/Gomega"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general Go strategist should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	if !strings.Contains(content, "CLAUDE.md for project-specific stack") {
		t.Error("general Go strategist missing generic stack reference")
	}
}

func TestGenerateMorpheusFiles_WithFeatures_GoSkillOwaspReview(t *testing.T) {
	ctx := testProjectContext()
	ctx.HasHMAC = true
	content := renderAndRead(t, ctx, ".claude/skills/owasp-review/SKILL.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Webhook signature verification", "webhook trigger"},
		{"JWT token validation or session management", "JWT trigger"},
		{"RabbitMQ message handling or queue configuration", "RabbitMQ trigger"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("Go owasp-review skill missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_NoFeatures_GoSkillOwaspReview(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/skills/owasp-review/SKILL.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"Webhook signature verification", "webhook trigger"},
		{"JWT token validation or session management", "JWT trigger"},
		{"RabbitMQ message handling or queue configuration", "RabbitMQ trigger"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("Go owasp-review skill without features should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	if !strings.Contains(content, "OWASP Top 10:2025 Reference") {
		t.Error("Go owasp-review skill missing OWASP reference table")
	}
}

func TestGenerateMorpheusFiles_WithFeatures_GoSkillSecretScan(t *testing.T) {
	ctx := testProjectContext()
	ctx.HasHMAC = true
	content := renderAndRead(t, ctx, ".claude/skills/secret-scan/SKILL.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Service-specific patterns", "service-specific patterns heading"},
		{"WEBHOOK_SECRET", "webhook secret pattern"},
		{"JWT_SECRET", "JWT secret pattern"},
		{"amqp://", "RabbitMQ URL pattern"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("Go secret-scan skill missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_NoFeatures_GoSkillSecretScan(t *testing.T) {
	content := renderAndRead(t, generalContext(), ".claude/skills/secret-scan/SKILL.md")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"Service-specific patterns", "service-specific patterns heading"},
		{"JWT_SECRET", "JWT secret pattern"},
		{"amqp://", "RabbitMQ URL pattern"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("Go secret-scan skill without features should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	mustContain := []struct {
		substr string
		label  string
	}{
		{"gitleaks detect", "gitleaks invocation"},
		{"AKIA", "AWS credential pattern"},
		{"ghp_", "GitHub token pattern"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("Go secret-scan skill missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_GoCLAUDEmd_ServiceScoped(t *testing.T) {
	for _, tc := range []struct {
		name string
		ctx  *ProjectContext
	}{
		{"microservice", testProjectContext()},
		{"general", generalContext()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := renderAndRead(t, tc.ctx, "CLAUDE.md")
			if !strings.Contains(content, "test-service_db") {
				t.Errorf("%s CLAUDE.md missing service-scoped database name 'test-service_db'", tc.name)
			}
			if !strings.Contains(content, "test-service-network") {
				t.Errorf("%s CLAUDE.md missing service-scoped network 'test-service-network'", tc.name)
			}
		})
	}
}

func TestGenerateMorpheusFiles_GoDockerCompose_ServiceScoped(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), "docker-compose.yml")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"test-service-network", "service-scoped network"},
		{"DATABASE_NAME: test-service_db", "service-scoped database name"},
		{"DATABASE_USER: test-service", "service-scoped database user"},
		{"test-service-api", "service-scoped container name"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("docker-compose.yml missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_GoMakefile(t *testing.T) {
	content := renderAndRead(t, testProjectContext(), "Makefile")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"test-service_db", "service-scoped database in DATABASE_DSN"},
		{"generate-wire", "Wire generate target"},
		{"wire ./cmd/api", "wire invocation for api"},
		{"github.com/google/wire/cmd/wire@latest", "wire install in install-tools"},
		{"ginkgo@latest", "ginkgo install in install-tools"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice Makefile missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_GoMakefile(t *testing.T) {
	content := renderAndRead(t, generalContext(), "Makefile")

	mustNotContain := []struct {
		substr string
		label  string
	}{
		{"generate-wire", "Wire generate target"},
		{"wire ./cmd", "wire invocation"},
		{"github.com/google/wire", "Wire install"},
		{"ginkgo@latest", "ginkgo install"},
	}

	for _, tc := range mustNotContain {
		if strings.Contains(content, tc.substr) {
			t.Errorf("general Makefile should NOT contain %s: found %q", tc.label, tc.substr)
		}
	}

	if !strings.Contains(content, "test-service_db") {
		t.Error("general Makefile missing service-scoped database name: expected 'test-service_db'")
	}
}

func TestGenerateMorpheusFiles_GoLocalConfigs_EnvVarPlaceholders(t *testing.T) {
	for _, rel := range []string{
		"external-configs/api/api-local.yaml",
		"external-configs/worker/worker-local.yaml",
	} {
		t.Run(rel, func(t *testing.T) {
			content := renderAndRead(t, testProjectContext(), rel)

			mustContain := []struct {
				substr string
				label  string
			}{
				{`"${DATABASE_USER:test-service}"`, "env-var placeholder for DATABASE_USER"},
				{`"${DATABASE_NAME:test-service_db}"`, "env-var placeholder for DATABASE_NAME"},
				{`"${RABBITMQ_URL:amqp://test-service:dev_password@localhost:5672/}"`, "env-var placeholder for RABBITMQ_URL"},
			}

			for _, tc := range mustContain {
				if !strings.Contains(content, tc.substr) {
					t.Errorf("%s missing %s: expected to find %q", rel, tc.label, tc.substr)
				}
			}
		})
	}
}

func TestGenerateMorpheusFiles_NodeAgents(t *testing.T) {
	dev := renderAndRead(t, nodeProjectContext(), ".claude/agents/developer.md")
	for _, s := range []string{"Express", "Prisma", "Pino"} {
		if !strings.Contains(dev, s) {
			t.Errorf("Node developer agent missing %q", s)
		}
	}

	mgr := renderAndRead(t, nodeProjectContext(), ".claude/agents/manager.md")
	if !strings.Contains(mgr, "Node.js/Express microservice") {
		t.Error("Node manager agent missing Node.js/Express microservice reference")
	}

	rev := renderAndRead(t, nodeProjectContext(), ".claude/agents/reviewer.md")
	for _, s := range []string{"4-layer architecture compliance", "Pino for ALL logging", "Constructor DI"} {
		if !strings.Contains(rev, s) {
			t.Errorf("Node reviewer agent missing %q", s)
		}
	}

	strat := renderAndRead(t, nodeProjectContext(), ".claude/agents/strategist.md")
	if !strings.Contains(strat, "Node.js, Express, Prisma, Pino, Jest, Zod") {
		t.Error("Node strategist agent missing Node.js stack reference")
	}

	tester := renderAndRead(t, nodeProjectContext(), ".claude/agents/tester.md")
	for _, s := range []string{"Jest", "Supertest", "jest.fn()"} {
		if !strings.Contains(tester, s) {
			t.Errorf("Node tester agent missing %q", s)
		}
	}
}

func TestGenerateMorpheusFiles_NodeSecurityAndSkills(t *testing.T) {
	ctx := nodeProjectContext()
	ctx.HasHMAC = true

	secWith := renderAndRead(t, ctx, ".claude/agents/security-reviewer.md")
	for _, s := range []string{"Service-specific checks", "JWT validation on all protected endpoints"} {
		if !strings.Contains(secWith, s) {
			t.Errorf("Node security-reviewer with features missing %q", s)
		}
	}

	secWithout := renderAndRead(t, generalNodeContext(), ".claude/agents/security-reviewer.md")
	if strings.Contains(secWithout, "Service-specific checks") {
		t.Error("Node security-reviewer without features should not contain Service-specific checks")
	}
	if !strings.Contains(secWithout, "OWASP Top 10:2025") {
		t.Error("Node security-reviewer missing OWASP Top 10:2025 reference")
	}

	owaspWith := renderAndRead(t, ctx, ".claude/skills/owasp-review/SKILL.md")
	for _, s := range []string{"Webhook signature verification", "JWT token validation or session management", "RabbitMQ message handling or queue configuration"} {
		if !strings.Contains(owaspWith, s) {
			t.Errorf("Node owasp-review skill with features missing %q", s)
		}
	}

	owaspWithout := renderAndRead(t, generalNodeContext(), ".claude/skills/owasp-review/SKILL.md")
	if strings.Contains(owaspWithout, "Webhook signature verification") {
		t.Error("Node owasp-review without features should not contain webhook trigger")
	}

	secretWith := renderAndRead(t, ctx, ".claude/skills/secret-scan/SKILL.md")
	for _, s := range []string{"Service-specific patterns", "WEBHOOK_SECRET", "JWT_SECRET"} {
		if !strings.Contains(secretWith, s) {
			t.Errorf("Node secret-scan skill with features missing %q", s)
		}
	}

	secretWithout := renderAndRead(t, generalNodeContext(), ".claude/skills/secret-scan/SKILL.md")
	if strings.Contains(secretWithout, "Service-specific patterns") {
		t.Error("Node secret-scan without features should not contain Service-specific patterns")
	}
	for _, s := range []string{"gitleaks detect", "ghp_"} {
		if !strings.Contains(secretWithout, s) {
			t.Errorf("Node secret-scan missing %q", s)
		}
	}
}

func TestGenerateMorpheusFiles_Microservice_NodeTaskDecisions(t *testing.T) {
	content := renderAndRead(t, nodeProjectContext(), "tasks/DECISIONS.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"test-service_db", "service-scoped database name"},
		{"Express 4.x", "Express framework ADR"},
		{"Prisma ORM", "Prisma ORM ADR"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("microservice Node tasks/DECISIONS.md missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

func TestGenerateMorpheusFiles_General_NodeTaskDecisions(t *testing.T) {
	content := renderAndRead(t, generalNodeContext(), "tasks/DECISIONS.md")

	mustContain := []struct {
		substr string
		label  string
	}{
		{"Add your rationale here", "generic rationale placeholder"},
		{"Architecture Pattern", "generic architecture decision"},
	}

	for _, tc := range mustContain {
		if !strings.Contains(content, tc.substr) {
			t.Errorf("general Node tasks/DECISIONS.md missing %s: expected to find %q", tc.label, tc.substr)
		}
	}
}

// assertMicroserviceTermsInConditionals scans template source text and verifies that each
// occurrence of an opinionated-stack term appears only within a {{ if .IsMicroservice }} block.
func assertMicroserviceTermsInConditionals(t *testing.T, tmplPath, content string, terms []string) {
	t.Helper()

	const isMicroserviceToken = "{{ if .IsMicroservice }}"
	const ifPrefix = "{{ if "
	const endToken = "{{ end }}"
	const elseToken = "{{ else }}"
	const elseTokenCompact = "{{else}}"

	type stackFrame struct {
		isMicroservice bool
	}

	insideMicroservice := make([]bool, len(content))
	var stack []stackFrame
	pos := 0

	stackHasMicroservice := func() bool {
		for _, f := range stack {
			if f.isMicroservice {
				return true
			}
		}
		return false
	}

	for pos < len(content) {
		if strings.HasPrefix(content[pos:], isMicroserviceToken) {
			stack = append(stack, stackFrame{isMicroservice: true})
			for i := pos; i < pos+len(isMicroserviceToken) && i < len(content); i++ {
				insideMicroservice[i] = stackHasMicroservice()
			}
			pos += len(isMicroserviceToken)
		} else if strings.HasPrefix(content[pos:], ifPrefix) {
			stack = append(stack, stackFrame{isMicroservice: false})
			inside := stackHasMicroservice()
			closeIdx := strings.Index(content[pos:], "}}")
			tokenLen := 2
			if closeIdx >= 0 {
				tokenLen = closeIdx + 2
			}
			for i := pos; i < pos+tokenLen && i < len(content); i++ {
				insideMicroservice[i] = inside
			}
			pos += tokenLen
		} else if strings.HasPrefix(content[pos:], elseToken) || strings.HasPrefix(content[pos:], elseTokenCompact) {
			tokenLen := len(elseToken)
			if strings.HasPrefix(content[pos:], elseTokenCompact) {
				tokenLen = len(elseTokenCompact)
			}
			if len(stack) > 0 {
				stack[len(stack)-1].isMicroservice = false
			}
			inside := stackHasMicroservice()
			for i := pos; i < pos+tokenLen && i < len(content); i++ {
				insideMicroservice[i] = inside
			}
			pos += tokenLen
		} else if strings.HasPrefix(content[pos:], endToken) {
			inside := stackHasMicroservice()
			for i := pos; i < pos+len(endToken) && i < len(content); i++ {
				insideMicroservice[i] = inside
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			pos += len(endToken)
		} else {
			insideMicroservice[pos] = stackHasMicroservice()
			pos++
		}
	}

	for _, term := range terms {
		searchFrom := 0
		for {
			idx := strings.Index(content[searchFrom:], term)
			if idx == -1 {
				break
			}
			absIdx := searchFrom + idx
			if !insideMicroservice[absIdx] {
				lineNum := strings.Count(content[:absIdx], "\n") + 1
				lineStart := strings.LastIndex(content[:absIdx], "\n") + 1
				lineEnd := strings.Index(content[absIdx:], "\n")
				var lineText string
				if lineEnd == -1 {
					lineText = content[lineStart:]
				} else {
					lineText = content[lineStart : absIdx+lineEnd]
				}
				t.Errorf("%s line %d: %q found outside {{ if .IsMicroservice }} block: %s",
					tmplPath, lineNum, term, strings.TrimSpace(lineText))
			}
			searchFrom = absIdx + len(term)
		}
	}
}
