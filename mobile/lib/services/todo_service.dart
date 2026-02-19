// Placeholder gRPC client wrapper.
// Once buf generates Dart stubs into lib/generated/, this service will wrap
// the generated TodoServiceClient and expose typed methods to the UI.
//
// Example (post-generation):
//
//   import '../generated/ztue/v1/todo.pbgrpc.dart';
//
//   class TodoService {
//     late final TodoServiceClient _client;
//
//     TodoService(String host, int port) {
//       final channel = ClientChannel(host, port: port, ...);
//       _client = TodoServiceClient(channel);
//     }
//
//     Future<List<ListProto>> getLists(String userId) async { ... }
//   }
