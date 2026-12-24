var request = require('supertest');
request = request('http://127.0.0.1:8080');
const WebSocket = require('ws');

async function registerChat() {
	try {
		const response = await request.post('/api/chat/register');
		return response.body;
	} catch (e) {
		console.error(e);
	}
}

async function sendChatMessage(message, accessToken, done) {
	const ws = new WebSocket(`ws://localhost:8080/ws?accessToken=${accessToken}`);

	async function onOpen() {
		ws.send(JSON.stringify(message), async function () {
			ws.close();
			// done();
		});
	}

	ws.on('open', onOpen);
}

async function listenForEvent(name, accessToken, done) {
	const ws = new WebSocket(`ws://localhost:8080/ws?accessToken=${accessToken}`);

	ws.on('message', function incoming(message) {
		const messages = message.split('\n');
		messages.forEach(function (message) {
			const event = JSON.parse(message);

			if (event.type === name) {
				done();
				ws.close();
			}
		});
	});
}

// Opens chat and keeps what arrives, for tests that need an answer.
async function connectChat(accessToken) {
	const ws = new WebSocket(`ws://localhost:8080/ws?accessToken=${accessToken}`);
	const events = [];
	const waiting = [];

	ws.on('message', function incoming(message) {
		message
			.toString()
			.split('\n')
			.filter(Boolean)
			.forEach(function (line) {
				events.push(JSON.parse(line));
			});
		waiting.forEach((check) => check());
	});
	await new Promise((resolve, reject) => {
		ws.on('open', resolve);
		ws.on('error', reject);
	});

	// Resolves with the first event that matches, whether or not it is here yet.
	function waitFor(matches, timeout = 4000) {
		return new Promise((resolve, reject) => {
			const timer = setTimeout(
				() =>
					reject(new Error(`no such event among ${JSON.stringify(events)}`)),
				timeout,
			);
			const check = () => {
				const event = events.find(matches);
				if (!event) return;
				clearTimeout(timer);
				resolve(event);
			};
			waiting.push(check);
			check();
		});
	}

	return {
		events,
		waitFor,
		send: (event) => ws.send(JSON.stringify(event)),
		close: () => ws.close(),
	};
}

module.exports.connectChat = connectChat;
module.exports.sendChatMessage = sendChatMessage;
module.exports.registerChat = registerChat;
module.exports.listenForEvent = listenForEvent;
