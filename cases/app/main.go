package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"

	pb "github.com/grpc-ecosystem/grpc-gateway/v2/examples/internal/cases/casespb"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type chat struct{ pb.UnimplementedChatServer }

func (chat) Plain(_ context.Context, m *pb.Msg) (*pb.Msg, error)            { return m, nil }
func (chat) Optional(_ context.Context, m *pb.Opt) (*pb.Opt, error)         { return m, nil }
func (chat) Aim(_ context.Context, m *pb.Target) (*pb.Target, error)        { return m, nil }
func (chat) TwoGroups(_ context.Context, m *pb.Two) (*pb.Two, error)        { return m, nil }
func (chat) Required(_ context.Context, m *pb.Need) (*pb.Need, error)       { return m, nil }
func (chat) OnlyOneof(_ context.Context, m *pb.Slot) (*pb.Slot, error)      { return m, nil }
func (chat) NestedOnly(_ context.Context, m *pb.Outer) (*pb.Outer, error)   { return m, nil }
func (chat) NestedMore(_ context.Context, m *pb.Deep) (*pb.Deep, error)     { return m, nil }
func (chat) Member(_ context.Context, m *pb.Kind) (*pb.Kind, error)         { return m, nil }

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
	go g.Serve(l)
	mux := runtime.NewServeMux()
	must(pb.RegisterChatHandlerFromEndpoint(context.Background(), mux, l.Addr().String(), []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}))
	s := httptest.NewServer(mux)
	for _, c := range [][2]string{
		{"/plain/u", `{"room":"r"}`}, {"/optional/u", `{"room":"r"}`},
		{"/aim/users/u", `{"text":"t"}`}, {"/aim/users/u", `{"room":"r"}`}, {"/aim/users/u", `{"user":"x"}`}, {"/aim/rooms/r", `{"user":"u"}`}, {"/aim/users/u", `{"room":null}`}, {"/aim/users/u", `{"room":""}`}, {"/nestedonly/u", `{"slot":{}}`},
		{"/two/u", `{"mail":"m"}`}, {"/two/u", `{"room":"r"}`},
		{"/required/u", `{"text":"t"}`}, {"/required/u", `{"room":"r"}`},
		{"/only/u", `{}`}, {"/only/u", `{"room":"r"}`},
		{"/nestedonly/u", `{"note":"n"}`}, {"/nestedonly/u", `{"slot":{"room":"r"}}`}, {"/nestedonly/u", `{"slot":{"user":"x"}}`},
		{"/nestedmore/u", `{"target":{"text":"t"}}`}, {"/nestedmore/u", `{"target":{"room":"r"}}`}, {"/nestedfield/u", `{"room":"r"}`},
		{"/member/1", `{"box":{"color":"red"}}`}, {"/member/1", `{"link":"l"}`},
	} {
		res, err := http.Post(s.URL+c[0], "application/json", strings.NewReader(c[1]))
		must(err)
		b, _ := io.ReadAll(res.Body)
		fmt.Printf("LIVE POST %s %s -> %d %s\n", c[0], c[1], res.StatusCode, strings.ReplaceAll(string(b), " ", ""))
	}
}
