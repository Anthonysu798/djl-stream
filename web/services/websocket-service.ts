import { MessageType, SocketEvent } from '../interfaces/socket-events';

export interface SocketMessage {
  type: MessageType;
  data: any;
}

// How long a connection has to last to count as a good one.
const STABLE_AFTER = 10_000;

// Between two attempts to get into the chat of a channel.
const LONGEST_WAIT = 60_000;

export default class WebsocketService {
  websocket: WebSocket;

  // Empty for a visitor of a channel who only reads.
  accessToken: string;

  host: string;

  // Which channel's chat this is. Empty for the server's own.
  channel: string;

  path: string;

  websocketReconnectTimer: ReturnType<typeof setTimeout>;

  isShutdown = false;

  backOff = 0;

  openedAt: number | null = null;

  // When something of the user was sent last. An answer of the server follows it.
  lastSentAt = 0;

  handleMessage?: (message: SocketEvent) => void;

  socketConnected?: () => void;

  socketDisconnected?: () => void;

  constructor(accessToken: string, path: string, host: string, channel = '') {
    this.accessToken = accessToken;
    this.channel = channel;
    this.path = path;
    this.websocketReconnectTimer = null;
    this.isShutdown = false;
    this.host = host;

    this.createAndConnect = this.createAndConnect.bind(this);
    this.shutdown = this.shutdown.bind(this);

    this.createAndConnect();
  }

  createAndConnect() {
    if (!this.host) {
      return;
    }

    if (this.isShutdown) {
      return;
    }

    const url = new URL(this.host);
    url.protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    url.pathname = '/ws';
    url.port = process.env.DEV_SOCKET_PORT || window.location.port;
    if (this.accessToken) url.searchParams.append('accessToken', this.accessToken);
    if (this.channel) url.searchParams.append('channel', this.channel);

    const ws = new WebSocket(url.toString());
    ws.onopen = this.onOpen.bind(this);
    ws.onclose = this.onClose.bind(this);
    ws.onmessage = this.onMessage.bind(this);

    this.websocket = ws;
  }

  onOpen() {
    if (this.websocketReconnectTimer) {
      clearTimeout(this.websocketReconnectTimer);
    }
    this.openedAt = Date.now();
    this.socketConnected?.();
  }

  onClose() {
    if (!this.isShutdown) {
      handleNetworkingError();
      this.socketDisconnected?.();
      this.scheduleReconnect();
    }
  }

  scheduleReconnect() {
    if (this.isShutdown) {
      return;
    }

    // Only a connection that lasted starts over, so one that keeps dropping
    // right away is tried less and less often.
    if (this.openedAt && Date.now() - this.openedAt >= STABLE_AFTER) {
      this.backOff = 0;
    }
    this.openedAt = null;

    if (this.websocketReconnectTimer) {
      clearTimeout(this.websocketReconnectTimer);
    }
    this.websocketReconnectTimer = setTimeout(
      this.createAndConnect,
      // Spread out, because a restart disconnects every viewer at once.
      Math.min(this.backOff, this.channel ? LONGEST_WAIT : 10_000) + Math.random() * 1000,
    );
    // A channel turns connections away when there are too many, or when somebody
    // is not wanted, and that looks the same as a lost one from here.
    this.backOff = this.channel
      ? Math.min(Math.max(1000, this.backOff * 2), LONGEST_WAIT)
      : this.backOff + 1000;
  }

  shutdown() {
    this.isShutdown = true;
    this.websocket.close();
  }

  /*
  onMessage is fired when an inbound object comes across the websocket.
  If the message is of type `PING` we send a `PONG` back and do not
  pass it along to listeners.
  */
  onMessage(e: SocketMessage) {
    // Optimization where multiple events can be sent within a
    // single websocket message. So split them if needed.
    const messages = e.data.split('\n');
    let socketEvent: SocketEvent;

    // eslint-disable-next-line no-plusplus
    for (let i = 0; i < messages.length; i++) {
      if (!messages[i].trim()) {
        // eslint-disable-next-line no-continue
        continue;
      }

      try {
        socketEvent = JSON.parse(messages[i]);
        if (this.handleMessage) {
          this.handleMessage(socketEvent);
        }
      } catch (err) {
        console.error(err, err.data);
        return;
      }

      if (!socketEvent.type) {
        console.error('No type provided', socketEvent);
        return;
      }

      // Send PONGs
      if (socketEvent.type === MessageType.PING) {
        this.sendPong();
      }
    }
  }

  isConnected(): boolean {
    return this.websocket?.readyState === this.websocket?.OPEN;
  }

  // Outbound: Other components can pass an object to `send`.
  send(socketEvent: any) {
    // Sanity check that what we're sending is a valid type.
    if (!socketEvent.type || !MessageType[socketEvent.type]) {
      console.warn(`Outbound message: Unknown socket message type: "${socketEvent.type}" sent.`);
    }

    if (socketEvent.type !== MessageType.PONG) this.lastSentAt = Date.now();
    const messageJSON = JSON.stringify(socketEvent);
    this.websocket.send(messageJSON);
  }

  // Reply to a PING as a keep alive.
  sendPong() {
    const pong = { type: MessageType.PONG };
    this.send(pong);
  }
}

function handleNetworkingError() {
  console.error(
    `Chat has been disconnected and is likely not working for you. It's possible you were removed from chat. If this is a server configuration issue, visit troubleshooting steps to resolve. https://github.com/Anthonysu798/djl-stream/blob/develop/docs/guide.md#troubleshooting`,
  );
}
