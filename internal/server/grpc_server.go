package server

import (
	"context"

	pb "searchcloud233-server/proto"
)

type GRPCServer struct {
	pb.UnimplementedSearchCloudServer
}

func NewGRPCServer() *GRPCServer {
	return &GRPCServer{}
}

func (s *GRPCServer) CreateIndex(ctx context.Context, req *pb.CreateIndexReq) (*pb.CreateIndexRes, error) {
	return &pb.CreateIndexRes{Ok: true}, nil
}

func (s *GRPCServer) DeleteIndex(ctx context.Context, req *pb.DeleteIndexReq) (*pb.DeleteIndexRes, error) {
	return &pb.DeleteIndexRes{Ok: true}, nil
}

func (s *GRPCServer) GetIndex(ctx context.Context, req *pb.GetIndexReq) (*pb.GetIndexRes, error) {
	return &pb.GetIndexRes{Name: req.Name}, nil
}

func (s *GRPCServer) UpdateMapping(ctx context.Context, req *pb.UpdateMappingReq) (*pb.UpdateMappingRes, error) {
	return &pb.UpdateMappingRes{Ok: true}, nil
}

func (s *GRPCServer) Search(ctx context.Context, req *pb.SearchReq) (*pb.SearchRes, error) {
	return &pb.SearchRes{}, nil
}

func (s *GRPCServer) IndexDoc(ctx context.Context, req *pb.IndexDocReq) (*pb.IndexDocRes, error) {
	return &pb.IndexDocRes{Ok: true}, nil
}

func (s *GRPCServer) BulkIndex(ctx context.Context, req *pb.BulkIndexReq) (*pb.BulkIndexRes, error) {
	return &pb.BulkIndexRes{Succeeded: int32(len(req.Docs))}, nil
}

func (s *GRPCServer) GetDoc(ctx context.Context, req *pb.GetDocReq) (*pb.GetDocRes, error) {
	return &pb.GetDocRes{Id: req.Id}, nil
}

func (s *GRPCServer) DeleteDoc(ctx context.Context, req *pb.DeleteDocReq) (*pb.DeleteDocRes, error) {
	return &pb.DeleteDocRes{Ok: true}, nil
}

func (s *GRPCServer) Aggregate(ctx context.Context, req *pb.AggregateReq) (*pb.AggregateRes, error) {
	return &pb.AggregateRes{}, nil
}

func (s *GRPCServer) ClusterStatus(ctx context.Context, req *pb.ClusterStatusReq) (*pb.ClusterStatusRes, error) {
	return &pb.ClusterStatusRes{}, nil
}

func (s *GRPCServer) JoinCluster(ctx context.Context, req *pb.JoinClusterReq) (*pb.JoinClusterRes, error) {
	return &pb.JoinClusterRes{Ok: true}, nil
}

func (s *GRPCServer) LeaveCluster(ctx context.Context, req *pb.LeaveClusterReq) (*pb.LeaveClusterRes, error) {
	return &pb.LeaveClusterRes{Ok: true}, nil
}

func (s *GRPCServer) GetTierStatus(ctx context.Context, req *pb.TierStatusReq) (*pb.TierStatusRes, error) {
	return &pb.TierStatusRes{}, nil
}

func (s *GRPCServer) MigrateTier(ctx context.Context, req *pb.MigrateTierReq) (*pb.MigrateTierRes, error) {
	return &pb.MigrateTierRes{Ok: true}, nil
}
