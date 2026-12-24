package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"

	pb "github.com/grpc-ecosystem/grpc-gateway/v2/examples/internal/proof/proofpb"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type chat struct{ pb.UnimplementedChatServer }

func (chat) Send(_ context.Context, m *pb.Msg) (*pb.Msg, error)        { return m, nil }
func (chat) Mixed(_ context.Context, m *pb.Msg) (*pb.Msg, error)       { return m, nil }
func (chat) Deep(_ context.Context, m *pb.Nested) (*pb.Nested, error)  { return m, nil }
func (chat) Aim(_ context.Context, m *pb.Target) (*pb.Target, error)   { return m, nil }

func (chat) AimDeep(_ context.Context, m *pb.Outer) (*pb.Outer, error) { return m, nil }

func (chat) Two(_ context.Context, m *pb.Msg) (*pb.Msg, error) { return m, nil }

func pdf() *httpbody.HttpBody {
	return &httpbody.HttpBody{ContentType: "application/pdf", Data: []byte("%PDF-1.7")}
}
func report() *pb.Report {
	return &pb.Report{File: pdf(), Parts: []*httpbody.HttpBody{pdf()}, Name: "n", Commented: pdf(), Titled: pdf(), Required: pdf(), Kind: &pb.Report_Pdf{Pdf: pdf()}, Typed: pdf()}
}

type files struct{ pb.UnimplementedFilesServer }

func (files) Direct(context.Context, *pb.Id) (*httpbody.HttpBody, error) { return pdf(), nil }
func (files) Whole(context.Context, *pb.Id) (*pb.Report, error)          { return report(), nil }
func (files) DirectStream(_ *pb.Id, s grpc.ServerStreamingServer[httpbody.HttpBody]) error {
	return s.Send(pdf())
}
func (files) TypeStream(_ *pb.Id, s grpc.ServerStreamingServer[httpbody.HttpBody]) error {
	return s.Send(pdf())
}
func (files) FileStream(_ *pb.Id, s grpc.ServerStreamingServer[pb.Report]) error { return s.Send(report()) }

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	g := grpc.NewServer()
	pb.RegisterChatServer(g, chat{})
	pb.RegisterFilesServer(g, files{})
	go g.Serve(l)
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	must(pb.RegisterChatHandlerFromEndpoint(context.Background(), mux, l.Addr().String(), opts))
	must(pb.RegisterFilesHandlerFromEndpoint(context.Background(), mux, l.Addr().String(), opts))
	s := httptest.NewServer(mux)
	for _, c := range [][3]string{
		{"POST", "/v1/users/u1/messages", `{"room":"r1","text":"hi"}`},
		{"POST", "/two/users/u1/messages", `{"room":"r1","text":"hi"}`},
		{"POST", "/v1/rooms/r1/messages", `{"user":"u1","text":"hi"}`},
		{"POST", "/v1/users/u1/rooms/r1/messages", `{"text":"hi"}`},
		{"POST", "/mixed/u1", `{"room":"r1","text":"hi"}`},
		{"POST", "/deep/a/1", `{"ref":{"name":"n"},"other":{"id":"2"}}`},
		{"POST", "/aim/users/u1", `{"text":"hi"}`},
		{"POST", "/aim/users/u1", `{"room":"r1","text":"hi"}`},
		{"POST", "/aimdeep/u1", `{"target":{"text":"hi"},"note":"n"}`},
		{"POST", "/aimdeep/u1", `{"target":{"room":"r1","text":"hi"}}`},
		{"POST", "/aimfield/u1", `{"room":"r1","text":"hi"}`},
		{"GET", "/direct/1", ""}, {"GET", "/directstream/1", ""}, {"GET", "/whole/1", ""}, {"GET", "/file/1", ""},
		{"GET", "/parts/1", ""}, {"GET", "/name/1", ""}, {"GET", "/titled/1", ""}, {"GET", "/required/1", ""}, {"GET", "/maybe/1", ""}, {"GET", "/pdf/1", ""},
		{"GET", "/filestream/1", ""}, {"GET", "/namestream/1", ""}, {"GET", "/typestream/1", ""},
	} {
		req, err := http.NewRequest(c[0], s.URL+c[1], bytes.NewBufferString(c[2]))
		must(err)
		res, err := http.DefaultClient.Do(req)
		must(err)
		b, _ := io.ReadAll(res.Body)
		body := strings.ReplaceAll(string(b), " ", "")
		if len(body) > 160 {
			body = body[:160] + "..."
		}
		fmt.Printf("LIVE %s %s %s -> %d %q %q\n", c[0], c[1], c[2], res.StatusCode, res.Header.Get("Content-Type"), body)
	}
}
