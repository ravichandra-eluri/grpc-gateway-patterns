package orders

import (
	"context"

	"google.golang.org/grpc"
)

// ServiceName is the fully-qualified gRPC service name matching the proto definition.
const ServiceName = "orders.v1.OrderService"

// RegisterServer registers the OrderService implementation with a gRPC server.
func RegisterServer(s *grpc.Server, svc Service) {
	s.RegisterService(&serviceDesc, svc)
}

// NewClient returns a gRPC client for the OrderService.
func NewClient(cc grpc.ClientConnInterface) Service {
	return &grpcClient{cc: cc}
}

// serviceDesc mirrors what protoc-gen-go would generate from orders.proto.
var serviceDesc = grpc.ServiceDesc{
	ServiceName: ServiceName,
	HandlerType: (*Service)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "CreateOrder", Handler: createOrderHandler},
		{MethodName: "GetOrder", Handler: getOrderHandler},
		{MethodName: "ListOrders", Handler: listOrdersHandler},
	},
	Streams: []grpc.StreamDesc{},
}

func createOrderHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := &CreateOrderRequest{}
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(Service).CreateOrder(ctx, req)
	}
	return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/CreateOrder"},
		func(ctx context.Context, req any) (any, error) {
			return srv.(Service).CreateOrder(ctx, req.(*CreateOrderRequest))
		})
}

func getOrderHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := &GetOrderRequest{}
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(Service).GetOrder(ctx, req)
	}
	return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/GetOrder"},
		func(ctx context.Context, req any) (any, error) {
			return srv.(Service).GetOrder(ctx, req.(*GetOrderRequest))
		})
}

func listOrdersHandler(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	req := &ListOrdersRequest{}
	if err := dec(req); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(Service).ListOrders(ctx, req)
	}
	return interceptor(ctx, req, &grpc.UnaryServerInfo{Server: srv, FullMethod: "/" + ServiceName + "/ListOrders"},
		func(ctx context.Context, req any) (any, error) {
			return srv.(Service).ListOrders(ctx, req.(*ListOrdersRequest))
		})
}

// grpcClient is the gRPC client implementation of Service.
type grpcClient struct{ cc grpc.ClientConnInterface }

func (c *grpcClient) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*Order, error) {
	out := &Order{}
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/CreateOrder", req, out)
}

func (c *grpcClient) GetOrder(ctx context.Context, req *GetOrderRequest) (*Order, error) {
	out := &Order{}
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/GetOrder", req, out)
}

func (c *grpcClient) ListOrders(ctx context.Context, req *ListOrdersRequest) (*ListOrdersResponse, error) {
	out := &ListOrdersResponse{}
	return out, c.cc.Invoke(ctx, "/"+ServiceName+"/ListOrders", req, out)
}
