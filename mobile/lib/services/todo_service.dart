import 'package:fixnum/fixnum.dart';
import 'package:grpc/grpc.dart';

import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import '../generated/ztue/v1/todo.pb.dart' as pb;
import '../generated/ztue/v1/todo.pbgrpc.dart';

const _kUserId = 'user-1';

class TodoService {
  late final ClientChannel _channel;
  late final TodoServiceClient _client;

  TodoService(String host, int port) {
    _channel = ClientChannel(
      host,
      port: port,
      options: const ChannelOptions(credentials: ChannelCredentials.insecure()),
    );
    _client = TodoServiceClient(_channel);
  }

  Future<List<pb.List_>> getLists() async {
    final response = await _client.listLists(
      ListListsRequest()..userId = _kUserId,
    );
    return response.lists;
  }

  Future<pb.List_> createList(String name) async {
    final response = await _client.createList(
      CreateListRequest()
        ..userId = _kUserId
        ..name = name,
    );
    return response.list;
  }

  Future<void> deleteList(String id) async {
    await _client.deleteList(
      DeleteListRequest()
        ..id = id
        ..userId = _kUserId,
    );
  }

  Future<List<pb.Todo>> getTodos(String listId) async {
    final response = await _client.listTodos(
      ListTodosRequest()
        ..userId = _kUserId
        ..listId = listId,
    );
    return response.todos;
  }

  Future<pb.Todo> createTodo(
    String listId,
    String title,
    DateTime? dueDate,
  ) async {
    final req = CreateTodoRequest()
      ..userId = _kUserId
      ..listId = listId
      ..title = title;
    if (dueDate != null) {
      req.dueDate = _toTimestamp(dueDate);
    }
    final response = await _client.createTodo(req);
    return response.todo;
  }

  Future<pb.Todo> completeTodo(String id, bool completed) async {
    final req = UpdateTodoRequest()
      ..id = id
      ..userId = _kUserId
      ..completed = completed;
    final response = await _client.updateTodo(req);
    return response.todo;
  }

  Future<void> deleteTodo(String id) async {
    await _client.deleteTodo(
      DeleteTodoRequest()
        ..id = id
        ..userId = _kUserId,
    );
  }

  Future<void> close() => _channel.shutdown();
}

Timestamp _toTimestamp(DateTime dt) {
  final ms = dt.millisecondsSinceEpoch;
  return Timestamp()
    ..seconds = Int64(ms ~/ 1000)
    ..nanos = (ms % 1000) * 1000000;
}
