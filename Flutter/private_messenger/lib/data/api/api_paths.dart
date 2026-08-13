class ApiPaths {
  const ApiPaths._();

  static const register = '/auth/register';
  static const login = '/auth/login';
  static const refresh = '/auth/refresh';
  static const logout = '/auth/logout';
  static const logoutAll = '/auth/logout-all';

  static const me = '/me';
  static const conversations = '/conversations';

  static String conversationMessages(String conversationId) => '/conversations/$conversationId/messages';
  static String messageById(String messageId) => '/messages/$messageId';

  static const mediaUpload = '/media/upload';
  static String mediaConfirm(String attachmentId) => '/media/upload/$attachmentId/confirm';
  static String mediaDownload(String attachmentId) => '/media/attachments/$attachmentId/download';
}
