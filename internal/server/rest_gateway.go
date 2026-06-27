package server

import (
	"encoding/json"
	"net/http"

	pb "searchcloud233-server/proto"
)

type RESTGateway struct {
	grpc *GRPCServer
}

func NewRESTGateway(grpc *GRPCServer) *RESTGateway {
	return &RESTGateway{grpc: grpc}
}

func (g *RESTGateway) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/cluster/status", g.clusterStatus)
	mux.HandleFunc("/es/", g.esProxy)
	return mux
}

func (g *RESTGateway) clusterStatus(w http.ResponseWriter, r *http.Request) {
	resp, _ := g.grpc.ClusterStatus(r.Context(), &pb.ClusterStatusReq{})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (g *RESTGateway) esProxy(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "message": "ES compatibility endpoint"})
}
