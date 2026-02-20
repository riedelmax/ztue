// This is a generated file - do not edit.
//
// Generated from ztue/v1/todo.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use list_Descriptor instead')
const List_$json = {
  '1': 'List',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'user_id', '3': 2, '4': 1, '5': 9, '10': 'userId'},
    {'1': 'name', '3': 3, '4': 1, '5': 9, '10': 'name'},
    {'1': 'position', '3': 4, '4': 1, '5': 5, '10': 'position'},
    {
      '1': 'created_at',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `List`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List list_Descriptor = $convert.base64Decode(
    'CgRMaXN0Eg4KAmlkGAEgASgJUgJpZBIXCgd1c2VyX2lkGAIgASgJUgZ1c2VySWQSEgoEbmFtZR'
    'gDIAEoCVIEbmFtZRIaCghwb3NpdGlvbhgEIAEoBVIIcG9zaXRpb24SOQoKY3JlYXRlZF9hdBgF'
    'IAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdA==');

@$core.Deprecated('Use todoDescriptor instead')
const Todo$json = {
  '1': 'Todo',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'user_id', '3': 2, '4': 1, '5': 9, '10': 'userId'},
    {'1': 'list_id', '3': 3, '4': 1, '5': 9, '10': 'listId'},
    {'1': 'title', '3': 4, '4': 1, '5': 9, '10': 'title'},
    {
      '1': 'due_date',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '9': 0,
      '10': 'dueDate',
      '17': true
    },
    {
      '1': 'completed_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '9': 1,
      '10': 'completedAt',
      '17': true
    },
    {
      '1': 'created_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
  '8': [
    {'1': '_due_date'},
    {'1': '_completed_at'},
  ],
};

/// Descriptor for `Todo`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List todoDescriptor = $convert.base64Decode(
    'CgRUb2RvEg4KAmlkGAEgASgJUgJpZBIXCgd1c2VyX2lkGAIgASgJUgZ1c2VySWQSFwoHbGlzdF'
    '9pZBgDIAEoCVIGbGlzdElkEhQKBXRpdGxlGAQgASgJUgV0aXRsZRI6CghkdWVfZGF0ZRgFIAEo'
    'CzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBIAFIHZHVlRGF0ZYgBARJCCgxjb21wbGV0ZW'
    'RfYXQYBiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wSAFSC2NvbXBsZXRlZEF0iAEB'
    'EjkKCmNyZWF0ZWRfYXQYByABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgljcmVhdG'
    'VkQXRCCwoJX2R1ZV9kYXRlQg8KDV9jb21wbGV0ZWRfYXQ=');

@$core.Deprecated('Use listListsRequestDescriptor instead')
const ListListsRequest$json = {
  '1': 'ListListsRequest',
  '2': [
    {'1': 'user_id', '3': 1, '4': 1, '5': 9, '10': 'userId'},
  ],
};

/// Descriptor for `ListListsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listListsRequestDescriptor = $convert.base64Decode(
    'ChBMaXN0TGlzdHNSZXF1ZXN0EhcKB3VzZXJfaWQYASABKAlSBnVzZXJJZA==');

@$core.Deprecated('Use listListsResponseDescriptor instead')
const ListListsResponse$json = {
  '1': 'ListListsResponse',
  '2': [
    {
      '1': 'lists',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.ztue.v1.List',
      '10': 'lists'
    },
  ],
};

/// Descriptor for `ListListsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listListsResponseDescriptor = $convert.base64Decode(
    'ChFMaXN0TGlzdHNSZXNwb25zZRIjCgVsaXN0cxgBIAMoCzINLnp0dWUudjEuTGlzdFIFbGlzdH'
    'M=');

@$core.Deprecated('Use createListRequestDescriptor instead')
const CreateListRequest$json = {
  '1': 'CreateListRequest',
  '2': [
    {'1': 'user_id', '3': 1, '4': 1, '5': 9, '10': 'userId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
  ],
};

/// Descriptor for `CreateListRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createListRequestDescriptor = $convert.base64Decode(
    'ChFDcmVhdGVMaXN0UmVxdWVzdBIXCgd1c2VyX2lkGAEgASgJUgZ1c2VySWQSEgoEbmFtZRgCIA'
    'EoCVIEbmFtZQ==');

@$core.Deprecated('Use createListResponseDescriptor instead')
const CreateListResponse$json = {
  '1': 'CreateListResponse',
  '2': [
    {'1': 'list', '3': 1, '4': 1, '5': 11, '6': '.ztue.v1.List', '10': 'list'},
  ],
};

/// Descriptor for `CreateListResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createListResponseDescriptor = $convert.base64Decode(
    'ChJDcmVhdGVMaXN0UmVzcG9uc2USIQoEbGlzdBgBIAEoCzINLnp0dWUudjEuTGlzdFIEbGlzdA'
    '==');

@$core.Deprecated('Use deleteListRequestDescriptor instead')
const DeleteListRequest$json = {
  '1': 'DeleteListRequest',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'user_id', '3': 2, '4': 1, '5': 9, '10': 'userId'},
  ],
};

/// Descriptor for `DeleteListRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteListRequestDescriptor = $convert.base64Decode(
    'ChFEZWxldGVMaXN0UmVxdWVzdBIOCgJpZBgBIAEoCVICaWQSFwoHdXNlcl9pZBgCIAEoCVIGdX'
    'Nlcklk');

@$core.Deprecated('Use deleteListResponseDescriptor instead')
const DeleteListResponse$json = {
  '1': 'DeleteListResponse',
};

/// Descriptor for `DeleteListResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteListResponseDescriptor =
    $convert.base64Decode('ChJEZWxldGVMaXN0UmVzcG9uc2U=');

@$core.Deprecated('Use listTodosRequestDescriptor instead')
const ListTodosRequest$json = {
  '1': 'ListTodosRequest',
  '2': [
    {'1': 'user_id', '3': 1, '4': 1, '5': 9, '10': 'userId'},
    {'1': 'list_id', '3': 2, '4': 1, '5': 9, '10': 'listId'},
  ],
};

/// Descriptor for `ListTodosRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listTodosRequestDescriptor = $convert.base64Decode(
    'ChBMaXN0VG9kb3NSZXF1ZXN0EhcKB3VzZXJfaWQYASABKAlSBnVzZXJJZBIXCgdsaXN0X2lkGA'
    'IgASgJUgZsaXN0SWQ=');

@$core.Deprecated('Use listTodosResponseDescriptor instead')
const ListTodosResponse$json = {
  '1': 'ListTodosResponse',
  '2': [
    {
      '1': 'todos',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.ztue.v1.Todo',
      '10': 'todos'
    },
  ],
};

/// Descriptor for `ListTodosResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listTodosResponseDescriptor = $convert.base64Decode(
    'ChFMaXN0VG9kb3NSZXNwb25zZRIjCgV0b2RvcxgBIAMoCzINLnp0dWUudjEuVG9kb1IFdG9kb3'
    'M=');

@$core.Deprecated('Use createTodoRequestDescriptor instead')
const CreateTodoRequest$json = {
  '1': 'CreateTodoRequest',
  '2': [
    {'1': 'user_id', '3': 1, '4': 1, '5': 9, '10': 'userId'},
    {'1': 'list_id', '3': 2, '4': 1, '5': 9, '10': 'listId'},
    {'1': 'title', '3': 3, '4': 1, '5': 9, '10': 'title'},
    {
      '1': 'due_date',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '9': 0,
      '10': 'dueDate',
      '17': true
    },
  ],
  '8': [
    {'1': '_due_date'},
  ],
};

/// Descriptor for `CreateTodoRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createTodoRequestDescriptor = $convert.base64Decode(
    'ChFDcmVhdGVUb2RvUmVxdWVzdBIXCgd1c2VyX2lkGAEgASgJUgZ1c2VySWQSFwoHbGlzdF9pZB'
    'gCIAEoCVIGbGlzdElkEhQKBXRpdGxlGAMgASgJUgV0aXRsZRI6CghkdWVfZGF0ZRgEIAEoCzIa'
    'Lmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBIAFIHZHVlRGF0ZYgBAUILCglfZHVlX2RhdGU=');

@$core.Deprecated('Use createTodoResponseDescriptor instead')
const CreateTodoResponse$json = {
  '1': 'CreateTodoResponse',
  '2': [
    {'1': 'todo', '3': 1, '4': 1, '5': 11, '6': '.ztue.v1.Todo', '10': 'todo'},
  ],
};

/// Descriptor for `CreateTodoResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createTodoResponseDescriptor = $convert.base64Decode(
    'ChJDcmVhdGVUb2RvUmVzcG9uc2USIQoEdG9kbxgBIAEoCzINLnp0dWUudjEuVG9kb1IEdG9kbw'
    '==');

@$core.Deprecated('Use updateTodoRequestDescriptor instead')
const UpdateTodoRequest$json = {
  '1': 'UpdateTodoRequest',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'user_id', '3': 2, '4': 1, '5': 9, '10': 'userId'},
    {
      '1': 'completed',
      '3': 3,
      '4': 1,
      '5': 8,
      '9': 0,
      '10': 'completed',
      '17': true
    },
    {
      '1': 'due_date',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '9': 1,
      '10': 'dueDate',
      '17': true
    },
  ],
  '8': [
    {'1': '_completed'},
    {'1': '_due_date'},
  ],
};

/// Descriptor for `UpdateTodoRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateTodoRequestDescriptor = $convert.base64Decode(
    'ChFVcGRhdGVUb2RvUmVxdWVzdBIOCgJpZBgBIAEoCVICaWQSFwoHdXNlcl9pZBgCIAEoCVIGdX'
    'NlcklkEiEKCWNvbXBsZXRlZBgDIAEoCEgAUgljb21wbGV0ZWSIAQESOgoIZHVlX2RhdGUYBCAB'
    'KAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wSAFSB2R1ZURhdGWIAQFCDAoKX2NvbXBsZX'
    'RlZEILCglfZHVlX2RhdGU=');

@$core.Deprecated('Use updateTodoResponseDescriptor instead')
const UpdateTodoResponse$json = {
  '1': 'UpdateTodoResponse',
  '2': [
    {'1': 'todo', '3': 1, '4': 1, '5': 11, '6': '.ztue.v1.Todo', '10': 'todo'},
  ],
};

/// Descriptor for `UpdateTodoResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateTodoResponseDescriptor = $convert.base64Decode(
    'ChJVcGRhdGVUb2RvUmVzcG9uc2USIQoEdG9kbxgBIAEoCzINLnp0dWUudjEuVG9kb1IEdG9kbw'
    '==');

@$core.Deprecated('Use deleteTodoRequestDescriptor instead')
const DeleteTodoRequest$json = {
  '1': 'DeleteTodoRequest',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'user_id', '3': 2, '4': 1, '5': 9, '10': 'userId'},
  ],
};

/// Descriptor for `DeleteTodoRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteTodoRequestDescriptor = $convert.base64Decode(
    'ChFEZWxldGVUb2RvUmVxdWVzdBIOCgJpZBgBIAEoCVICaWQSFwoHdXNlcl9pZBgCIAEoCVIGdX'
    'Nlcklk');

@$core.Deprecated('Use deleteTodoResponseDescriptor instead')
const DeleteTodoResponse$json = {
  '1': 'DeleteTodoResponse',
};

/// Descriptor for `DeleteTodoResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteTodoResponseDescriptor =
    $convert.base64Decode('ChJEZWxldGVUb2RvUmVzcG9uc2U=');
