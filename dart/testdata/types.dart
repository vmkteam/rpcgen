/// Code generated from jsonrpc schema by rpcgen v2.5.x with dart v1.1.1; DO NOT EDIT.

import 'package:equatable/equatable.dart';
import 'package:json_annotation/json_annotation.dart';
import 'package:smd_annotations/annotations.dart';

part 'types.g.dart';

@JsonSerializable()
class GeoPoint1 extends Equatable {
  @JsonKey(name: 'x', defaultValue: 0)
  final int x;

  GeoPoint1({
    required this.x,
  });

  Map<String, dynamic> toJson() => _$GeoPoint1ToJson(this);

  factory GeoPoint1.fromJson(Map<String, dynamic> json) =>
      _$GeoPoint1FromJson(json);

  @override
  List<Object?> get props => [
        x,
      ];
}

@JsonSerializable()
class Item extends Equatable {
  @JsonKey(name: 'active', defaultValue: false)
  final bool active;
  /// Go map or any
  @JsonKey(name: 'attrs', defaultValue: {})
  final Map<String, dynamic> attrs;
  @JsonKey(name: 'extra')
  final Map<String, dynamic>? extra;
  @JsonKey(name: 'history', defaultValue: [])
  final List<Map<String, dynamic>> history;
  /// reserved word
  @JsonKey(name: 'new', defaultValue: '')
  final String new_;
  @JsonKey(name: 'origin')
  final GeoPoint1 origin;
  @JsonKey(name: 'price', defaultValue: 0.0)
  final double price;
  /// member of Equatable
  @JsonKey(name: 'props')
  final Map<String, dynamic>? props_;
  /// definition without properties
  @JsonKey(name: 'raw', defaultValue: {})
  final Map<String, dynamic> raw;
  @JsonKey(name: 'raws', defaultValue: [])
  final List<Map<String, dynamic>> raws;
  @JsonKey(name: 'route', defaultValue: [])
  final List<GeoPoint1> route;

  Item({
    required this.active,
    required this.attrs,
    this.extra,
    required this.history,
    required this.new_,
    required this.origin,
    required this.price,
    this.props_,
    required this.raw,
    required this.raws,
    required this.route,
  });

  Map<String, dynamic> toJson() => _$ItemToJson(this);

  factory Item.fromJson(Map<String, dynamic> json) =>
      _$ItemFromJson(json);

  @override
  List<Object?> get props => [
        active,
        attrs,
        extra,
        history,
        new_,
        origin,
        price,
        props_,
        raw,
        raws,
        route,
      ];
}

@JsonSerializable()
class TypesGetParams {
  @JsonKey(name: 'filter')
  final Map<String, dynamic> filter;
  /// reserved word
  @JsonKey(name: 'in')
  final String? in_;
  @JsonKey(name: 'sort')
  final Map<String, dynamic>? sort;

  TypesGetParams({
    required this.filter,
    this.in_,
    this.sort,
  });

  Map<String, dynamic> toJson() => _$TypesGetParamsToJson(this);

  factory TypesGetParams.fromJson(Map<String, dynamic> json) =>
      _$TypesGetParamsFromJson(json);
}


/// Error codes of types.Get.
abstract final class TypesGetErrors {
  /// internal error
  static const int codeMinus32603 = -32603;
  static const int code0 = 0;
  /// bad request
  static const int code400 = 400;
  /// not found
  static const int code404 = 404;
}


TypesRPC typesRPCInstance({required RPC rpc}) => _TypesRPC(rpc: rpc);
@RPCNamespace('types')
abstract class TypesRPC {
  @RPCMethod('Any')
  Future<void> any();
  @RPCMethod('AnyList')
  Future<void> anyList();
  @RPCMethod('Get')
  Future<Item> get(TypesGetParams params);
  @RPCMethod('Origin')
  Future<GeoPoint1> origin();
}
