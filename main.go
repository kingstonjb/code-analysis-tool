package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type KnativePolicy struct {
	MinScale int    `json:"minScale"`
	MaxScale int    `json:"maxScale"`
	Target   int    `json:"target"`
	CPU      Resource `json:"cpu"`
	Memory   Resource `json:"memory"`
}

type Resource struct {
	Request string `json:"request"`
	Limit   string `json:"limit"`
}

type Finding struct {
	Category    string `json:"category"`
	Issue       string `json:"issue"`
	Severity    string `json:"severity"`
	Recommendation string `json:"recommendation"`
}

type Analysis struct {
	Findings        []Finding `json:"findings"`
	BestPractices   []string  `json:"bestPractices"`
	OptimizationScore int    `json:"optimizationScore"`
}

func main() {
	var codePath = flag.String("code", "", "Path to Quarkus code directory")
	var policyFile = flag.String("policy", "", "Path to Knative policy JSON file")
	flag.Parse()

	if *codePath == "" || *policyFile == "" {
		fmt.Println("Usage: go run main.go -code <quarkus-code-path> -policy <policy-json-file>")
		os.Exit(1)
	}

	policy, err := loadPolicy(*policyFile)
	if err != nil {
		fmt.Printf("Error loading policy: %v\n", err)
		os.Exit(1)
	}

	analysis := analyzeQuarkusCode(*codePath, policy)
	printResults(analysis)
}

func loadPolicy(policyFile string) (*KnativePolicy, error) {
	data, err := os.ReadFile(policyFile)
	if err != nil {
		return nil, err
	}

	var policy KnativePolicy
	err = json.Unmarshal(data, &policy)
	return &policy, err
}

func analyzeQuarkusCode(codePath string, policy *KnativePolicy) *Analysis {
	analysis := &Analysis{
		Findings: []Finding{},
		BestPractices: []string{
			"Use @ApplicationScoped for stateless beans",
			"Implement health checks with SmallRye Health",
			"Configure native compilation for faster startup",
			"Use reactive programming for better resource utilization",
			"Implement graceful shutdown handling",
		},
		OptimizationScore: 100,
	}

	// Comprehensive scans
	scanForStartupOptimizations(codePath, analysis)
	scanForResourceUsage(codePath, analysis, policy)
	scanForHealthChecks(codePath, analysis)
	scanForNativeConfiguration(codePath, analysis)
	scanForReactivePatterns(codePath, analysis)
	scanForDatabaseOptimizations(codePath, analysis)
	scanForSecurityPractices(codePath, analysis)
	scanForLoggingOptimizations(codePath, analysis)
	scanForCachingPatterns(codePath, analysis)
	scanForGracefulShutdown(codePath, analysis)
	scanForMetricsAndTracing(codePath, analysis)

	return analysis
}

func scanForStartupOptimizations(codePath string, analysis *Analysis) {
	propsPath := filepath.Join(codePath, "src/main/resources/application.properties")
	if content, err := os.ReadFile(propsPath); err == nil {
		props := string(content)
		
		if !strings.Contains(props, "quarkus.native.enable-jni") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Startup",
				Issue: "Native JNI not configured",
				Severity: "Medium",
				Recommendation: "Add quarkus.native.enable-jni=false for faster startup if JNI not needed",
			})
			analysis.OptimizationScore -= 10
		}

		if !strings.Contains(props, "quarkus.hibernate-orm.database.generation") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Startup",
				Issue: "Database generation not optimized",
				Severity: "Low",
				Recommendation: "Set quarkus.hibernate-orm.database.generation=none in production",
			})
			analysis.OptimizationScore -= 5
		}
	}
}

func scanForResourceUsage(codePath string, analysis *Analysis, policy *KnativePolicy) {
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		code := string(content)
		
		blockingPatterns := []string{
			"Thread.sleep",
			"synchronized",
			"BlockingQueue",
			"CountDownLatch",
		}

		for _, pattern := range blockingPatterns {
			if strings.Contains(code, pattern) {
				analysis.Findings = append(analysis.Findings, Finding{
					Category: "Performance",
					Issue: fmt.Sprintf("Blocking operation found: %s in %s", pattern, filepath.Base(path)),
					Severity: "High",
					Recommendation: "Replace with reactive alternatives for better Knative scaling",
				})
				analysis.OptimizationScore -= 15
			}
		}

		return nil
	})

	if policy.CPU.Request == "100m" && policy.Memory.Request == "128Mi" {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Resources",
			Issue: "Low resource allocation may cause startup delays",
			Severity: "Medium",
			Recommendation: "Consider increasing CPU request to 200m for faster cold starts",
		})
		analysis.OptimizationScore -= 10
	}
}

func scanForHealthChecks(codePath string, analysis *Analysis) {
	hasHealthCheck := false
	
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		if strings.Contains(string(content), "@Health") || 
		   strings.Contains(string(content), "HealthCheck") {
			hasHealthCheck = true
		}

		return nil
	})

	if !hasHealthCheck {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Health",
			Issue: "No health checks implemented",
			Severity: "High",
			Recommendation: "Implement liveness and readiness probes for proper Knative scaling",
		})
		analysis.OptimizationScore -= 20
	}
}

func scanForNativeConfiguration(codePath string, analysis *Analysis) {
	dockerfilePath := filepath.Join(codePath, "src/main/docker/Dockerfile.native")
	if _, err := os.Stat(dockerfilePath); os.IsNotExist(err) {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Native",
			Issue: "Native Dockerfile not found",
			Severity: "Medium",
			Recommendation: "Use native compilation for faster cold starts in Knative",
		})
		analysis.OptimizationScore -= 15
	}
}

func scanForReactivePatterns(codePath string, analysis *Analysis) {
	hasReactive := false
	
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		code := string(content)
		reactivePatterns := []string{
			"Uni<",
			"Multi<",
			"@ReactiveTransactional",
			"Mutiny",
		}

		for _, pattern := range reactivePatterns {
			if matched, _ := regexp.MatchString(pattern, code); matched {
				hasReactive = true
				break
			}
		}

		return nil
	})

	if !hasReactive {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Reactive",
			Issue: "No reactive patterns detected",
			Severity: "Medium",
			Recommendation: "Consider using reactive programming for better resource utilization",
		})
		analysis.OptimizationScore -= 10
	}
}

func scanForDatabaseOptimizations(codePath string, analysis *Analysis) {
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		code := string(content)
		
		if strings.Contains(code, "@PersistenceContext") && !strings.Contains(code, "@Transactional") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Performance",
				Issue: "EntityManager without transaction management",
				Severity: "High",
				Recommendation: "Use @Transactional or reactive Panache for better resource management",
			})
			analysis.OptimizationScore -= 15
		}

		if strings.Contains(code, "findById") && strings.Contains(code, "for(") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Performance",
				Issue: "Potential N+1 query pattern detected",
				Severity: "High",
				Recommendation: "Use batch queries or @NamedEntityGraph to avoid N+1 problems",
			})
			analysis.OptimizationScore -= 20
		}

		return nil
	})
}

func scanForSecurityPractices(codePath string, analysis *Analysis) {
	propsPath := filepath.Join(codePath, "src/main/resources/application.properties")
	if content, err := os.ReadFile(propsPath); err == nil {
		props := string(content)
		
		if strings.Contains(props, "password=") && !strings.Contains(props, "${") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Security",
				Issue: "Hardcoded credentials in properties",
				Severity: "High",
				Recommendation: "Use environment variables or Kubernetes secrets",
			})
			analysis.OptimizationScore -= 25
		}

		if !strings.Contains(props, "quarkus.http.cors") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Security",
				Issue: "CORS not configured",
				Severity: "Medium",
				Recommendation: "Configure CORS for production security",
			})
			analysis.OptimizationScore -= 10
		}
	}
}

func scanForLoggingOptimizations(codePath string, analysis *Analysis) {
	propsPath := filepath.Join(codePath, "src/main/resources/application.properties")
	if content, err := os.ReadFile(propsPath); err == nil {
		props := string(content)
		
		if !strings.Contains(props, "quarkus.log.level") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Performance",
				Issue: "Log level not optimized",
				Severity: "Low",
				Recommendation: "Set quarkus.log.level=WARN in production for better performance",
			})
			analysis.OptimizationScore -= 5
		}

		if !strings.Contains(props, "quarkus.log.console.json") {
			analysis.Findings = append(analysis.Findings, Finding{
				Category: "Observability",
				Issue: "JSON logging not enabled",
				Severity: "Medium",
				Recommendation: "Enable JSON logging for better Knative log aggregation",
			})
			analysis.OptimizationScore -= 10
		}
	}
}

func scanForCachingPatterns(codePath string, analysis *Analysis) {
	hasCaching := false
	
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		code := string(content)
		if strings.Contains(code, "@CacheResult") || strings.Contains(code, "@Cached") {
			hasCaching = true
		}

		return nil
	})

	if !hasCaching {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Performance",
			Issue: "No caching mechanisms detected",
			Severity: "Medium",
			Recommendation: "Implement caching for frequently accessed data to reduce cold start impact",
		})
		analysis.OptimizationScore -= 10
	}
}

func scanForGracefulShutdown(codePath string, analysis *Analysis) {
	hasShutdownHook := false
	
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		code := string(content)
		if strings.Contains(code, "@PreDestroy") || strings.Contains(code, "ShutdownEvent") {
			hasShutdownHook = true
		}

		return nil
	})

	if !hasShutdownHook {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Reliability",
			Issue: "No graceful shutdown handling",
			Severity: "High",
			Recommendation: "Implement @PreDestroy or ShutdownEvent for proper Knative termination",
		})
		analysis.OptimizationScore -= 15
	}
}

func scanForMetricsAndTracing(codePath string, analysis *Analysis) {
	hasMetrics := false
	hasTracing := false
	
	filepath.WalkDir(codePath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".java") {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		code := string(content)
		if strings.Contains(code, "@Counted") || strings.Contains(code, "@Timed") {
			hasMetrics = true
		}
		if strings.Contains(code, "@Traced") || strings.Contains(code, "Tracer") {
			hasTracing = true
		}

		return nil
	})

	if !hasMetrics {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Observability",
			Issue: "No metrics instrumentation",
			Severity: "Medium",
			Recommendation: "Add MicroProfile Metrics for Knative autoscaling insights",
		})
		analysis.OptimizationScore -= 10
	}

	if !hasTracing {
		analysis.Findings = append(analysis.Findings, Finding{
			Category: "Observability",
			Issue: "No distributed tracing",
			Severity: "Low",
			Recommendation: "Implement OpenTracing for request flow visibility",
		})
		analysis.OptimizationScore -= 5
	}
}

func printResults(analysis *Analysis) {
	fmt.Println("=== QUARKUS KNATIVE OPTIMIZATION ANALYSIS ===\n")
	
	fmt.Printf("Optimization Score: %d/100\n\n", analysis.OptimizationScore)
	
	if len(analysis.Findings) > 0 {
		fmt.Println("FINDINGS:")
		for i, finding := range analysis.Findings {
			fmt.Printf("%d. [%s] %s\n", i+1, finding.Severity, finding.Issue)
			fmt.Printf("   Category: %s\n", finding.Category)
			fmt.Printf("   Recommendation: %s\n\n", finding.Recommendation)
		}
	}

	fmt.Println("BEST PRACTICES:")
	for i, practice := range analysis.BestPractices {
		fmt.Printf("%d. %s\n", i+1, practice)
	}

	fmt.Println("\nKNATIVE-SPECIFIC RECOMMENDATIONS:")
	fmt.Println("• Set minScale=0 for cost optimization")
	fmt.Println("• Configure concurrency target based on application capacity")
	fmt.Println("• Use native compilation for sub-second cold starts")
	fmt.Println("• Implement proper health checks for scaling decisions")
	fmt.Println("• Optimize memory usage to fit within limits")
}
