/// Code generated from jsonrpc schema by rpcgen v2.5.x with dart v1.1.0; DO NOT EDIT.

import 'package:json_annotation/json_annotation.dart';
import 'package:smd_annotations/annotations.dart';

part 'print.g.dart';

@JsonSerializable()
class PrintPrintAnythingParams {
  @JsonKey(name: 's')
  final Map<String, dynamic> s;

  PrintPrintAnythingParams({
    required this.s,
  });

  Map<String, dynamic> toJson() => _$PrintPrintAnythingParamsToJson(this);

  factory PrintPrintAnythingParams.fromJson(Map<String, dynamic> json) =>
      _$PrintPrintAnythingParamsFromJson(json);
}

@JsonSerializable()
class PrintPrintOptionalParams {
  @JsonKey(name: 's')
  final String? s;

  PrintPrintOptionalParams({
    this.s,
  });

  Map<String, dynamic> toJson() => _$PrintPrintOptionalParamsToJson(this);

  factory PrintPrintOptionalParams.fromJson(Map<String, dynamic> json) =>
      _$PrintPrintOptionalParamsFromJson(json);
}

@JsonSerializable()
class PrintPrintOptionalWithDefaultParams {
  @JsonKey(name: 's')
  final String? s;

  PrintPrintOptionalWithDefaultParams({
    this.s,
  });

  Map<String, dynamic> toJson() => _$PrintPrintOptionalWithDefaultParamsToJson(this);

  factory PrintPrintOptionalWithDefaultParams.fromJson(Map<String, dynamic> json) =>
      _$PrintPrintOptionalWithDefaultParamsFromJson(json);
}

@JsonSerializable()
class PrintPrintRequiredParams {
  @JsonKey(name: 's')
  final String s;

  PrintPrintRequiredParams({
    required this.s,
  });

  Map<String, dynamic> toJson() => _$PrintPrintRequiredParamsToJson(this);

  factory PrintPrintRequiredParams.fromJson(Map<String, dynamic> json) =>
      _$PrintPrintRequiredParamsFromJson(json);
}

@JsonSerializable()
class PrintPrintRequiredDefaultParams {
  @JsonKey(name: 's')
  final String? s;

  PrintPrintRequiredDefaultParams({
    this.s,
  });

  Map<String, dynamic> toJson() => _$PrintPrintRequiredDefaultParamsToJson(this);

  factory PrintPrintRequiredDefaultParams.fromJson(Map<String, dynamic> json) =>
      _$PrintPrintRequiredDefaultParamsFromJson(json);
}



PrintRPC printRPCInstance({required RPC rpc}) => _PrintRPC(rpc: rpc);
@RPCNamespace('print')
abstract class PrintRPC {
  @RPCMethod('PrintAnything')
  Future<void> printAnything(PrintPrintAnythingParams params);
  @RPCMethod('PrintOptional')
  Future<String> printOptional(PrintPrintOptionalParams params);
  @RPCMethod('PrintOptionalWithDefault')
  Future<String> printOptionalWithDefault(PrintPrintOptionalWithDefaultParams params);
  @RPCMethod('PrintRequired')
  Future<String> printRequired(PrintPrintRequiredParams params);
  @RPCMethod('PrintRequiredDefault')
  Future<String> printRequiredDefault(PrintPrintRequiredDefaultParams params);
}
