import { setup } from '../../support/setup.js';

// Losing the connection is the point of this spec, and the page logs it.
setup({ ignoredErrors: ['Chat has been disconnected'] });

describe(`Chat after the connection was lost`, () => {
	const sockets = [];
	let isOffline;

	const hide = (text) =>
		cy
			.adminRequest('GET', 'http://localhost:8080/api/admin/chat/messages')
			.then(({ body }) => {
				const { id } = body.find((message) => message.body.includes(text));
				cy.adminRequest(
					'POST',
					'http://localhost:8080/api/admin/chat/messagevisibility',
					{ idArray: [id], visible: false },
				);
			});

	// One journey in one test, so that a retry starts it over.
	it('Shows what was missed, and no longer what was hidden', () => {
		const run = Date.now();
		const stays = `stays ${run}`;
		const hidden = `hidden meanwhile ${run}`;
		const missed = `missed ${run}`;

		isOffline = false;
		cy.on('window:before:load', (win) => {
			const { WebSocket } = win;
			// While offline, the chat connects to a port where nothing listens.
			// eslint-disable-next-line no-param-reassign
			win.WebSocket = class extends WebSocket {
				constructor(url, protocols) {
					const isChat = new URL(url).pathname === '/ws';
					super(isChat && isOffline ? 'ws://localhost:1' : url, protocols);
					if (isChat) sockets.push(this);
				}
			};
		});
		cy.visit('http://localhost:8080/embed/chat/readwrite');
		cy.wrap(sockets).should((list) => {
			expect(list.at(-1)?.readyState).to.equal(WebSocket.OPEN);
		});

		cy.adminRequest(
			'POST',
			'http://localhost:8080/api/admin/accesstokens/create',
			{ name: 'reconnect-bot', scopes: ['CAN_SEND_MESSAGES'] },
		).then(({ body: { accessToken } }) => {
			const send = (body) =>
				cy.request({
					method: 'POST',
					url: 'http://localhost:8080/api/integrations/chat/send',
					headers: { Authorization: `Bearer ${accessToken}` },
					body: { body },
				});

			send(stays);
			send(hidden);
			cy.contains('.chat-message_user', stays).should('be.visible');
			cy.contains('.chat-message_user', hidden).should('be.visible');

			cy.then(() => {
				isOffline = true;
				sockets.forEach((socket) => socket.close());
			});
			cy.wrap(sockets).should((list) => {
				list.forEach(({ readyState }) =>
					expect(readyState).to.equal(WebSocket.CLOSED),
				);
			});
			send(missed);
			hide(hidden);
			cy.contains(missed).should('not.exist');
			cy.contains('.chat-message_user', hidden).should('be.visible');

			cy.then(() => {
				isOffline = false;
			});
			// The page waits up to ten seconds between attempts.
			cy.contains('.chat-message_user', missed, { timeout: 20000 }).should(
				'be.visible',
			);
			cy.contains('.chat-message_user', stays).should('be.visible');
			cy.contains(hidden).should('not.exist');
		});
	});
});
