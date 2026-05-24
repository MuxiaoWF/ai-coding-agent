package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"ai-coding-agent/proto"
	"ai-coding-agent/services/tools/internal/filesystem"
	"ai-coding-agent/services/tools/internal/search"
	"ai-coding-agent/services/tools/internal/terminal"

	"google.golang.org/grpc"
)

type toolServer struct {
	proto.UnimplementedToolServiceServer
	reader   *filesystem.FileReader
	lister   *filesystem.DirLister
	searcher *search.Searcher
	patcher  *filesystem.FilePatcher
	runner   *terminal.Runner
}

func (s *toolServer) ReadFile(ctx context.Context, req *proto.ReadFileRequest) (*proto.ReadFileResponse, error) {
	result, err := s.reader.ReadFile(req.GetPath(), int(req.GetStartLine()), int(req.GetEndLine()))
	if err != nil {
		return &proto.ReadFileResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}
	return &proto.ReadFileResponse{
		Content:    result.Content,
		TotalLines: int32(result.TotalLines),
		Success:    true,
	}, nil
}

func (s *toolServer) ListDirectory(ctx context.Context, req *proto.ListDirectoryRequest) (*proto.ListDirectoryResponse, error) {
	entries, err := s.lister.List(req.GetPath())
	if err != nil {
		return &proto.ListDirectoryResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}
	pbEntries := make([]*proto.FileEntry, len(entries))
	for i, e := range entries {
		pbEntries[i] = &proto.FileEntry{
			Name:  e.Name,
			Path:  e.Path,
			IsDir: e.IsDir,
		}
	}
	return &proto.ListDirectoryResponse{
		Entries: pbEntries,
		Success: true,
	}, nil
}

func (s *toolServer) SearchFiles(ctx context.Context, req *proto.SearchFilesRequest) (*proto.SearchFilesResponse, error) {
	results, err := s.searcher.SearchFiles(req.GetDirectory(), req.GetPattern(), req.GetFileGlob())
	if err != nil {
		return &proto.SearchFilesResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	pbResults := make([]*proto.SearchResult, len(results))
	for i, r := range results {
		pbResults[i] = &proto.SearchResult{
			FilePath:    r.FilePath,
			LineNumber:  int32(r.LineNumber),
			LineContent: r.LineContent,
		}
	}

	return &proto.SearchFilesResponse{
		Results: pbResults,
		Success: true,
	}, nil
}

func (s *toolServer) PatchFile(ctx context.Context, req *proto.PatchFileRequest) (*proto.PatchFileResponse, error) {
	err := s.patcher.PatchFile(req.GetFilePath(), req.GetUnifiedDiff())
	if err != nil {
		return &proto.PatchFileResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}
	return &proto.PatchFileResponse{
		Success:     true,
		AppliedDiff: req.GetUnifiedDiff(),
	}, nil
}

func (s *toolServer) RunCommand(ctx context.Context, req *proto.RunCommandRequest) (*proto.RunCommandResponse, error) {
	result, err := s.runner.Run(req.GetCommand(), req.GetWorkingDir(), int(req.GetTimeoutSeconds()))
	if err != nil {
		return &proto.RunCommandResponse{
			Success:  false,
			Error:    err.Error(),
			ExitCode: -1,
		}, nil
	}
	return &proto.RunCommandResponse{
		Stdout:   result.Stdout,
		Stderr:   result.Stderr,
		ExitCode: int32(result.ExitCode),
		Success:  result.ExitCode == 0,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":8083")
	if err != nil {
		log.Fatalf("failed to listen on :8083: %v", err)
	}

	s := grpc.NewServer()
	proto.RegisterToolServiceServer(s, &toolServer{
		reader:   filesystem.NewFileReader(),
		lister:   filesystem.NewDirLister(),
		searcher: search.NewSearcher(),
		patcher:  filesystem.NewFilePatcher(),
		runner:   terminal.NewRunner(),
	})

	fmt.Println("Tool service listening on :8083")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
