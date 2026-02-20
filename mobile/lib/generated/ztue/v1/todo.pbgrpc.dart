// This is a generated file - do not edit.
//
// Generated from ztue/v1/todo.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:grpc/service_api.dart' as $grpc;
import 'package:protobuf/protobuf.dart' as $pb;

import 'todo.pb.dart' as $0;

export 'todo.pb.dart';

@$pb.GrpcServiceName('ztue.v1.TodoService')
class TodoServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  TodoServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ListListsResponse> listLists(
    $0.ListListsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listLists, request, options: options);
  }

  $grpc.ResponseFuture<$0.CreateListResponse> createList(
    $0.CreateListRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createList, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteListResponse> deleteList(
    $0.DeleteListRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteList, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListTodosResponse> listTodos(
    $0.ListTodosRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listTodos, request, options: options);
  }

  $grpc.ResponseFuture<$0.CreateTodoResponse> createTodo(
    $0.CreateTodoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createTodo, request, options: options);
  }

  $grpc.ResponseFuture<$0.UpdateTodoResponse> updateTodo(
    $0.UpdateTodoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateTodo, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteTodoResponse> deleteTodo(
    $0.DeleteTodoRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteTodo, request, options: options);
  }

  // method descriptors

  static final _$listLists =
      $grpc.ClientMethod<$0.ListListsRequest, $0.ListListsResponse>(
          '/ztue.v1.TodoService/ListLists',
          ($0.ListListsRequest value) => value.writeToBuffer(),
          $0.ListListsResponse.fromBuffer);
  static final _$createList =
      $grpc.ClientMethod<$0.CreateListRequest, $0.CreateListResponse>(
          '/ztue.v1.TodoService/CreateList',
          ($0.CreateListRequest value) => value.writeToBuffer(),
          $0.CreateListResponse.fromBuffer);
  static final _$deleteList =
      $grpc.ClientMethod<$0.DeleteListRequest, $0.DeleteListResponse>(
          '/ztue.v1.TodoService/DeleteList',
          ($0.DeleteListRequest value) => value.writeToBuffer(),
          $0.DeleteListResponse.fromBuffer);
  static final _$listTodos =
      $grpc.ClientMethod<$0.ListTodosRequest, $0.ListTodosResponse>(
          '/ztue.v1.TodoService/ListTodos',
          ($0.ListTodosRequest value) => value.writeToBuffer(),
          $0.ListTodosResponse.fromBuffer);
  static final _$createTodo =
      $grpc.ClientMethod<$0.CreateTodoRequest, $0.CreateTodoResponse>(
          '/ztue.v1.TodoService/CreateTodo',
          ($0.CreateTodoRequest value) => value.writeToBuffer(),
          $0.CreateTodoResponse.fromBuffer);
  static final _$updateTodo =
      $grpc.ClientMethod<$0.UpdateTodoRequest, $0.UpdateTodoResponse>(
          '/ztue.v1.TodoService/UpdateTodo',
          ($0.UpdateTodoRequest value) => value.writeToBuffer(),
          $0.UpdateTodoResponse.fromBuffer);
  static final _$deleteTodo =
      $grpc.ClientMethod<$0.DeleteTodoRequest, $0.DeleteTodoResponse>(
          '/ztue.v1.TodoService/DeleteTodo',
          ($0.DeleteTodoRequest value) => value.writeToBuffer(),
          $0.DeleteTodoResponse.fromBuffer);
}

@$pb.GrpcServiceName('ztue.v1.TodoService')
abstract class TodoServiceBase extends $grpc.Service {
  $core.String get $name => 'ztue.v1.TodoService';

  TodoServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListListsRequest, $0.ListListsResponse>(
        'ListLists',
        listLists_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.ListListsRequest.fromBuffer(value),
        ($0.ListListsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CreateListRequest, $0.CreateListResponse>(
        'CreateList',
        createList_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.CreateListRequest.fromBuffer(value),
        ($0.CreateListResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteListRequest, $0.DeleteListResponse>(
        'DeleteList',
        deleteList_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.DeleteListRequest.fromBuffer(value),
        ($0.DeleteListResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListTodosRequest, $0.ListTodosResponse>(
        'ListTodos',
        listTodos_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.ListTodosRequest.fromBuffer(value),
        ($0.ListTodosResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CreateTodoRequest, $0.CreateTodoResponse>(
        'CreateTodo',
        createTodo_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.CreateTodoRequest.fromBuffer(value),
        ($0.CreateTodoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateTodoRequest, $0.UpdateTodoResponse>(
        'UpdateTodo',
        updateTodo_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.UpdateTodoRequest.fromBuffer(value),
        ($0.UpdateTodoResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteTodoRequest, $0.DeleteTodoResponse>(
        'DeleteTodo',
        deleteTodo_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.DeleteTodoRequest.fromBuffer(value),
        ($0.DeleteTodoResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListListsResponse> listLists_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ListListsRequest> $request) async {
    return listLists($call, await $request);
  }

  $async.Future<$0.ListListsResponse> listLists(
      $grpc.ServiceCall call, $0.ListListsRequest request);

  $async.Future<$0.CreateListResponse> createList_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CreateListRequest> $request) async {
    return createList($call, await $request);
  }

  $async.Future<$0.CreateListResponse> createList(
      $grpc.ServiceCall call, $0.CreateListRequest request);

  $async.Future<$0.DeleteListResponse> deleteList_Pre($grpc.ServiceCall $call,
      $async.Future<$0.DeleteListRequest> $request) async {
    return deleteList($call, await $request);
  }

  $async.Future<$0.DeleteListResponse> deleteList(
      $grpc.ServiceCall call, $0.DeleteListRequest request);

  $async.Future<$0.ListTodosResponse> listTodos_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ListTodosRequest> $request) async {
    return listTodos($call, await $request);
  }

  $async.Future<$0.ListTodosResponse> listTodos(
      $grpc.ServiceCall call, $0.ListTodosRequest request);

  $async.Future<$0.CreateTodoResponse> createTodo_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CreateTodoRequest> $request) async {
    return createTodo($call, await $request);
  }

  $async.Future<$0.CreateTodoResponse> createTodo(
      $grpc.ServiceCall call, $0.CreateTodoRequest request);

  $async.Future<$0.UpdateTodoResponse> updateTodo_Pre($grpc.ServiceCall $call,
      $async.Future<$0.UpdateTodoRequest> $request) async {
    return updateTodo($call, await $request);
  }

  $async.Future<$0.UpdateTodoResponse> updateTodo(
      $grpc.ServiceCall call, $0.UpdateTodoRequest request);

  $async.Future<$0.DeleteTodoResponse> deleteTodo_Pre($grpc.ServiceCall $call,
      $async.Future<$0.DeleteTodoRequest> $request) async {
    return deleteTodo($call, await $request);
  }

  $async.Future<$0.DeleteTodoResponse> deleteTodo(
      $grpc.ServiceCall call, $0.DeleteTodoRequest request);
}
