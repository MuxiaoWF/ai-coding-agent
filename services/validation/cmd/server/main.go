package main

import (
	"context"
	"log"
	"net"

	"ai-coding-agent/proto"
	"ai-coding-agent/services/validation/internal/lint"
	"ai-coding-agent/services/validation/internal/review"
	"ai-coding-agent/services/validation/internal/security"
	"ai-coding-agent/services/validation/internal/tests"
	"ai-coding-agent/services/validation/internal/types"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

type validationServer struct {
	proto.UnimplementedValidationServiceServer
	testRunner *tests.Runner
	lintRunner *lint.Runner
	typeCheck  *types.Checker
	secScanner *security.Scanner
	reviewer   *review.Reviewer // nil if LLM not configured
}

func (s *validationServer) Validate(ctx context.Context, req *proto.ValidateRequest) (*proto.ValidateResponse, error) {
	projectPath := req.GetProjectPath()
	language := req.GetLanguage()

	resp := &proto.ValidateResponse{Success: true}

	// Run tests
	testResult, err := s.testRunner.Run(ctx, projectPath, language)
	if err != nil {
		log.Printf("tests error: %v", err)
	} else {
		resp.Tests = toProtoTestResult(testResult)
	}

	// Run linter
	lintResults, err := s.lintRunner.Run(ctx, projectPath, language)
	if err != nil {
		log.Printf("lint error: %v", err)
	} else {
		resp.Lint = toProtoLintResults(lintResults)
	}

	// Run type checker
	typeResult, err := s.typeCheck.Run(ctx, projectPath, language)
	if err != nil {
		log.Printf("typecheck error: %v", err)
	} else {
		resp.TypeCheck = toProtoTypeCheckResult(typeResult)
	}

	// Run security scanner
	secIssues, err := s.secScanner.Run(ctx, projectPath, language)
	if err != nil {
		log.Printf("security error: %v", err)
	} else {
		resp.Security = toProtoSecurityIssues(secIssues)
	}

	return resp, nil
}

func (s *validationServer) RunTests(ctx context.Context, req *proto.TestRequest) (*proto.TestResponse, error) {
	result, err := s.testRunner.Run(ctx, req.GetProjectPath(), req.GetLanguage())
	if err != nil {
		return &proto.TestResponse{Success: false, Error: err.Error()}, nil
	}
	return &proto.TestResponse{Result: toProtoTestResult(result), Success: result.Passed}, nil
}

func (s *validationServer) RunLinter(ctx context.Context, req *proto.LintRequest) (*proto.LintResponse, error) {
	results, err := s.lintRunner.Run(ctx, req.GetProjectPath(), req.GetLanguage())
	if err != nil {
		return &proto.LintResponse{Success: false, Error: err.Error()}, nil
	}
	return &proto.LintResponse{Results: toProtoLintResults(results), Success: true}, nil
}

func (s *validationServer) RunTypeCheck(ctx context.Context, req *proto.TypeCheckRequest) (*proto.TypeCheckResponse, error) {
	result, err := s.typeCheck.Run(ctx, req.GetProjectPath(), req.GetLanguage())
	if err != nil {
		return &proto.TypeCheckResponse{Success: false, Error: err.Error()}, nil
	}
	return &proto.TypeCheckResponse{Result: toProtoTypeCheckResult(result), Success: result.Passed}, nil
}

func (s *validationServer) SecurityScan(ctx context.Context, req *proto.ScanRequest) (*proto.ScanResponse, error) {
	issues, err := s.secScanner.Run(ctx, req.GetProjectPath(), req.GetLanguage())
	if err != nil {
		return &proto.ScanResponse{Success: false, Error: err.Error()}, nil
	}
	return &proto.ScanResponse{Issues: toProtoSecurityIssues(issues), Success: true}, nil
}

func (s *validationServer) CodeReview(ctx context.Context, req *proto.ReviewRequest) (*proto.ReviewResponse, error) {
	if s.reviewer == nil {
		return &proto.ReviewResponse{
			Success: false,
			Error:   "LLM not configured (set LLM_API_KEY)",
		}, nil
	}

	comments, err := s.reviewer.Review(ctx, req.GetDiff(), req.GetProjectPath(), req.GetLanguage())
	if err != nil {
		return &proto.ReviewResponse{Success: false, Error: err.Error()}, nil
	}
	return &proto.ReviewResponse{Comments: toProtoReviewComments(comments), Success: true}, nil
}

// --- Proto conversion helpers ---

func toProtoTestResult(r *tests.TestResult) *proto.TestResult {
	return &proto.TestResult{
		Passed:       r.Passed,
		Total:        r.Total,
		PassedCount:  r.PassedCount,
		FailedCount:  r.FailedCount,
		SkippedCount: r.SkippedCount,
		DurationMs:   r.DurationMs,
		Output:       r.Output,
	}
}

func toProtoLintResults(results []lint.Result) []*proto.LintResult {
	out := make([]*proto.LintResult, len(results))
	for i, r := range results {
		out[i] = &proto.LintResult{
			File:     r.File,
			Line:     r.Line,
			Column:   r.Column,
			Severity: r.Severity,
			Message:  r.Message,
			Rule:     r.Rule,
		}
	}
	return out
}

func toProtoTypeCheckResult(r *types.Result) *proto.TypeCheckResult {
	errors := make([]*proto.TypeCheckError, len(r.Errors))
	for i, e := range r.Errors {
		errors[i] = &proto.TypeCheckError{
			File:    e.File,
			Line:    e.Line,
			Message: e.Message,
		}
	}
	return &proto.TypeCheckResult{Passed: r.Passed, Errors: errors}
}

func toProtoSecurityIssues(issues []security.Issue) []*proto.SecurityIssue {
	out := make([]*proto.SecurityIssue, len(issues))
	for i, iss := range issues {
		out[i] = &proto.SecurityIssue{
			File:        iss.File,
			Line:        iss.Line,
			Severity:    iss.Severity,
			RuleId:      iss.RuleID,
			Description: iss.Description,
		}
	}
	return out
}

func toProtoReviewComments(comments []review.Comment) []*proto.ReviewComment {
	out := make([]*proto.ReviewComment, len(comments))
	for i, c := range comments {
		out[i] = &proto.ReviewComment{
			File:     c.File,
			Line:     c.Line,
			Severity: c.Severity,
			Comment:  c.Comment,
		}
	}
	return out
}

func main() {
	// Load .env file (ignore error if not present)
	_ = godotenv.Load()

	lis, err := net.Listen("tcp", ":8084")
	if err != nil {
		log.Fatalf("failed to listen on :8084: %v", err)
	}

	// Try to create reviewer (optional — requires LLM_API_KEY)
	var rev *review.Reviewer
	rev, err = review.New(context.Background())
	if err != nil {
		log.Printf("LLM reviewer not available: %v", err)
		rev = nil
	}

	s := grpc.NewServer()
	proto.RegisterValidationServiceServer(s, &validationServer{
		testRunner: tests.NewRunner(),
		lintRunner: lint.New(),
		typeCheck:  types.New(),
		secScanner: security.New(),
		reviewer:   rev,
	})

	log.Println("Validation service listening on :8084")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
