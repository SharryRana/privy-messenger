sealed class AppError implements Exception {
  const AppError(this.code, this.message);

  final String code;
  final String message;
}

class UnauthorizedError extends AppError {
  const UnauthorizedError() : super('unauthenticated', 'Please sign in again.');
}

class ExpiredSessionError extends AppError {
  const ExpiredSessionError() : super('token_expired', 'Session expired. Please sign in again.');
}

class NetworkError extends AppError {
  const NetworkError(String message) : super('network_error', message);
}

class UnknownError extends AppError {
  const UnknownError() : super('unknown_error', 'Something went wrong.');
}
