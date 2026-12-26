/// Code generated from jsonrpc schema by rpcgen v2.5.x with dart v1.1.0; DO NOT EDIT.

import 'package:equatable/equatable.dart';
import 'package:json_annotation/json_annotation.dart';
import 'package:smd_annotations/annotations.dart';

part 'arith.g.dart';

@JsonSerializable()
class ModelPoint extends Equatable {
  @JsonKey(name: 'ConnectedObject', defaultValue: {})
  final Map<String, dynamic> ConnectedObject;
  /// coordinate
  @JsonKey(name: 'X', defaultValue: 0)
  final int X;
  /// coordinate
  @JsonKey(name: 'Y', defaultValue: 0)
  final int Y;

  ModelPoint({
    required this.ConnectedObject,
    required this.X,
    required this.Y,
  });

  Map<String, dynamic> toJson() => _$ModelPointToJson(this);

  factory ModelPoint.fromJson(Map<String, dynamic> json) =>
      _$ModelPointFromJson(json);

  @override
  List<Object?> get props => [
        ConnectedObject,
        X,
        Y,
      ];
}

@JsonSerializable()
class Quotient extends Equatable {
  /// Quo docs
  @JsonKey(name: 'Quo', defaultValue: 0)
  final int Quo;
  /// Rem docs
  @JsonKey(name: 'rem', defaultValue: 0)
  final int rem;

  Quotient({
    required this.Quo,
    required this.rem,
  });

  Map<String, dynamic> toJson() => _$QuotientToJson(this);

  factory Quotient.fromJson(Map<String, dynamic> json) =>
      _$QuotientFromJson(json);

  @override
  List<Object?> get props => [
        Quo,
        rem,
      ];
}

@JsonSerializable()
class ArithCheckErrorParams {
  @JsonKey(name: 'isErr')
  final bool isErr;

  ArithCheckErrorParams({
    required this.isErr,
  });

  Map<String, dynamic> toJson() => _$ArithCheckErrorParamsToJson(this);

  factory ArithCheckErrorParams.fromJson(Map<String, dynamic> json) =>
      _$ArithCheckErrorParamsFromJson(json);
}

@JsonSerializable()
class ArithCheckZenRPCErrorParams {
  @JsonKey(name: 'isErr')
  final bool isErr;

  ArithCheckZenRPCErrorParams({
    required this.isErr,
  });

  Map<String, dynamic> toJson() => _$ArithCheckZenRPCErrorParamsToJson(this);

  factory ArithCheckZenRPCErrorParams.fromJson(Map<String, dynamic> json) =>
      _$ArithCheckZenRPCErrorParamsFromJson(json);
}

@JsonSerializable()
class ArithDivideParams {
  /// the a
  @JsonKey(name: 'a')
  final int a;
  /// the b
  @JsonKey(name: 'b')
  final int b;

  ArithDivideParams({
    required this.a,
    required this.b,
  });

  Map<String, dynamic> toJson() => _$ArithDivideParamsToJson(this);

  factory ArithDivideParams.fromJson(Map<String, dynamic> json) =>
      _$ArithDivideParamsFromJson(json);
}

@JsonSerializable()
class ArithDoSomethingWithPointParams {
  @JsonKey(name: 'p')
  final ModelPoint p;

  ArithDoSomethingWithPointParams({
    required this.p,
  });

  Map<String, dynamic> toJson() => _$ArithDoSomethingWithPointParamsToJson(this);

  factory ArithDoSomethingWithPointParams.fromJson(Map<String, dynamic> json) =>
      _$ArithDoSomethingWithPointParamsFromJson(json);
}

@JsonSerializable()
class ArithMultiplyParams {
  @JsonKey(name: 'a')
  final int a;
  @JsonKey(name: 'b')
  final int b;

  ArithMultiplyParams({
    required this.a,
    required this.b,
  });

  Map<String, dynamic> toJson() => _$ArithMultiplyParamsToJson(this);

  factory ArithMultiplyParams.fromJson(Map<String, dynamic> json) =>
      _$ArithMultiplyParamsFromJson(json);
}

@JsonSerializable()
class ArithPowParams {
  @JsonKey(name: 'base')
  final double base;
  /// exponent could be empty
  @JsonKey(name: 'exp')
  final double? exp;

  ArithPowParams({
    required this.base,
    this.exp,
  });

  Map<String, dynamic> toJson() => _$ArithPowParamsToJson(this);

  factory ArithPowParams.fromJson(Map<String, dynamic> json) =>
      _$ArithPowParamsFromJson(json);
}

@JsonSerializable()
class ArithSumParams {
  @JsonKey(name: 'a')
  final int a;
  @JsonKey(name: 'b')
  final int b;

  ArithSumParams({
    required this.a,
    required this.b,
  });

  Map<String, dynamic> toJson() => _$ArithSumParamsToJson(this);

  factory ArithSumParams.fromJson(Map<String, dynamic> json) =>
      _$ArithSumParamsFromJson(json);
}

@JsonSerializable()
class ArithSumArrayParams {
  @JsonKey(name: 'array')
  final List<double>? array;

  ArithSumArrayParams({
    this.array,
  });

  Map<String, dynamic> toJson() => _$ArithSumArrayParamsToJson(this);

  factory ArithSumArrayParams.fromJson(Map<String, dynamic> json) =>
      _$ArithSumArrayParamsFromJson(json);
}


/// Error codes of arith.CheckError.
abstract final class ArithCheckErrorErrors {
  /// test error
  static const int code500 = 500;
}

/// Error codes of arith.CheckZenRPCError.
abstract final class ArithCheckZenRPCErrorErrors {
  /// test error
  static const int code500 = 500;
}

/// Error codes of arith.Divide.
abstract final class ArithDivideErrors {
  /// we do not serve 1
  static const int code401 = 401;
}


ArithRPC arithRPCInstance({required RPC rpc}) => _ArithRPC(rpc: rpc);
@RPCNamespace('arith')
abstract class ArithRPC {
  /// CheckError throws error is isErr true.
  @RPCMethod('CheckError')
  Future<void> checkError(ArithCheckErrorParams params);
  /// CheckZenRPCError throws zenrpc error is isErr true.
  @RPCMethod('CheckZenRPCError')
  Future<void> checkZenRPCError(ArithCheckZenRPCErrorParams params);
  /// Divide divides two numbers.
  @RPCMethod('Divide')
  Future<Quotient?> divide(ArithDivideParams params);
  @RPCMethod('DoSomething')
  Future<void> doSomething();
  @RPCMethod('DoSomethingWithPoint')
  Future<ModelPoint> doSomethingWithPoint(ArithDoSomethingWithPointParams params);
  @RPCMethod('GetPoints')
  Future<List<ModelPoint>> getPoints();
  /// Multiply multiples two digits and returns result.
  @RPCMethod('Multiply')
  Future<int> multiply(ArithMultiplyParams params);
  /// Pi returns math.Pi.
  @RPCMethod('Pi')
  Future<double> pi();
  @RPCMethod('Positive')
  Future<bool> positive();
  /// Pow returns x**y, the base-x exponential of y. If Exp is not set then default value is 2.
  @RPCMethod('Pow')
  Future<double> pow(ArithPowParams params);
  /// Sum sums two digits and returns error with error code as result and IP from context.
  @RPCMethod('Sum')
  Future<bool> sum(ArithSumParams params);
  /// SumArray returns sum all items from array
  @RPCMethod('SumArray')
  Future<double> sumArray(ArithSumArrayParams params);
}
