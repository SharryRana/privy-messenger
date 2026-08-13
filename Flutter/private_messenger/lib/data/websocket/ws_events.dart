class WsEvents {
  const WsEvents._();

  static const connectionReady = 'connection.ready';
  static const ping = 'ping';
  static const pong = 'pong';

  static const messageSend = 'message.send';
  static const messageAck = 'message.ack';
  static const messageNew = 'message.new';
  static const messageUpdated = 'message.updated';
  static const messageDeleted = 'message.deleted';

  static const messageDelivered = 'message.delivered';
  static const messageRead = 'message.read';
  static const receiptDelivered = 'receipt.delivered';
  static const receiptRead = 'receipt.read';

  static const typingStart = 'typing.start';
  static const typingStop = 'typing.stop';
  static const typingStarted = 'typing.started';
  static const typingStopped = 'typing.stopped';

  static const syncRequest = 'sync.request';
  static const syncResult = 'sync.result';

  static const sessionRevoked = 'session.revoked';
  static const error = 'error';
}
