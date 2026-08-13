import 'package:dio/dio.dart';

import '../errors/app_error.dart';

AppError mapNetworkError(Object error) {
  if (error is DioException) {
    final code = error.response?.statusCode;
    if (code == 401) {
      return const UnauthorizedError();
    }
    if (code == 403) {
      return const ExpiredSessionError();
    }
    return NetworkError(error.message ?? 'Network request failed.');
  }

  return const UnknownError();
}
