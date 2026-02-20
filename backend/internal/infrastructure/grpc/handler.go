// Package grpc is the anti-corruption layer between proto types and the domain.
// It is the ONLY package that imports generated proto types.
// All translation between proto messages and domain objects happens here.
package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	apptodo "github.com/riedel/ztue/internal/application/todo"
	tododom "github.com/riedel/ztue/internal/domain/todo"
	pb "github.com/riedel/ztue/internal/infrastructure/grpc/pb/ztue/v1"
)

// Handler implements pb.TodoServiceServer.
type Handler struct {
	pb.UnimplementedTodoServiceServer
	svc *apptodo.Service
}

// NewHandler creates a Handler wired to the given application service.
func NewHandler(svc *apptodo.Service) *Handler {
	return &Handler{svc: svc}
}

// ─── List RPCs ────────────────────────────────────────────────────────────────

func (h *Handler) ListLists(ctx context.Context, req *pb.ListListsRequest) (*pb.ListListsResponse, error) {
	lists, err := h.svc.ListLists(ctx, req.UserId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list lists: %v", err)
	}
	resp := &pb.ListListsResponse{Lists: make([]*pb.List, len(lists))}
	for i, l := range lists {
		resp.Lists[i] = domainListToProto(l)
	}
	return resp, nil
}

func (h *Handler) CreateList(ctx context.Context, req *pb.CreateListRequest) (*pb.CreateListResponse, error) {
	l, err := h.svc.CreateList(ctx, req.UserId, req.Name)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "create list: %v", err)
	}
	return &pb.CreateListResponse{List: domainListToProto(l)}, nil
}

func (h *Handler) DeleteList(ctx context.Context, req *pb.DeleteListRequest) (*pb.DeleteListResponse, error) {
	if err := h.svc.DeleteList(ctx, req.Id, req.UserId); err != nil {
		return nil, status.Errorf(codes.Internal, "delete list: %v", err)
	}
	return &pb.DeleteListResponse{}, nil
}

// ─── Todo RPCs ────────────────────────────────────────────────────────────────

func (h *Handler) ListTodos(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	todos, err := h.svc.ListTodos(ctx, req.UserId, req.ListId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list todos: %v", err)
	}
	resp := &pb.ListTodosResponse{Todos: make([]*pb.Todo, len(todos))}
	for i, t := range todos {
		resp.Todos[i] = domainTodoToProto(t)
	}
	return resp, nil
}

func (h *Handler) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoResponse, error) {
	dueDate := tododom.NoDueDate()
	if req.DueDate != nil {
		dueDate = tododom.NewDueDate(req.DueDate.AsTime())
	}
	t, err := h.svc.CreateTodo(ctx, req.UserId, req.ListId, req.Title, dueDate)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "create todo: %v", err)
	}
	return &pb.CreateTodoResponse{Todo: domainTodoToProto(t)}, nil
}

func (h *Handler) UpdateTodo(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.UpdateTodoResponse, error) {
	var (
		t   tododom.Todo
		err error
	)

	if req.Completed != nil && *req.Completed {
		t, err = h.svc.CompleteTodo(ctx, req.Id, req.UserId)
	} else if req.Completed != nil && !*req.Completed {
		t, err = h.svc.UncompleteTodo(ctx, req.Id, req.UserId)
	} else if req.DueDate != nil {
		t, err = h.svc.RescheduleTodo(ctx, req.Id, req.UserId, tododom.NewDueDate(req.DueDate.AsTime()))
	} else {
		return nil, status.Error(codes.InvalidArgument, "no update fields provided")
	}

	if err != nil {
		return nil, status.Errorf(codes.Internal, "update todo: %v", err)
	}
	return &pb.UpdateTodoResponse{Todo: domainTodoToProto(t)}, nil
}

func (h *Handler) DeleteTodo(ctx context.Context, req *pb.DeleteTodoRequest) (*pb.DeleteTodoResponse, error) {
	if err := h.svc.DeleteTodo(ctx, req.Id, req.UserId); err != nil {
		return nil, status.Errorf(codes.Internal, "delete todo: %v", err)
	}
	return &pb.DeleteTodoResponse{}, nil
}

// ─── Translation helpers ──────────────────────────────────────────────────────

func domainListToProto(l tododom.List) *pb.List {
	return &pb.List{
		Id:        l.ID,
		UserId:    l.UserID,
		Name:      l.Name.String(),
		Position:  int32(l.Position),
		CreatedAt: timestamppb.New(l.CreatedAt),
	}
}

func domainTodoToProto(t tododom.Todo) *pb.Todo {
	proto := &pb.Todo{
		Id:        t.ID,
		UserId:    t.UserID,
		ListId:    t.ListID,
		Title:     t.Title.String(),
		CreatedAt: timestamppb.New(t.CreatedAt),
	}
	if t.DueDate.IsSet() {
		proto.DueDate = timestamppb.New(t.DueDate.Time())
	}
	if t.CompletedAt != nil {
		proto.CompletedAt = timestamppb.New(*t.CompletedAt)
	}
	return proto
}
