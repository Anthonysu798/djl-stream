# Tests

## Load Tests

1. Install [artillery](https://artillery.io/) with npm.
1. Start an instance of the server on localhost.
1. `artillery run load/httpGetTest.yaml` for endpoint load tests.
1. `artillery run load/hls.yaml` for video load tests. This one also needs the `artillery-plugin-hls` package.
1. `node chatLoadTest.js` in `load/` for chat load tests, after `npm install && npm install --no-save node-fetch@2` there.


## Chat test

This will send automated fake chat messages to your localhost instance.
Edit the messages, usernames or point to a different instance.

1. `npm install`
1. `node fakeChat.js`

## Public Testing

Run `./test/test-local.sh` and it'll create a public URL that you can access your local DJL Stream instance from. This is particularly useful for testing mobile and other external devices, as well as webhooks. Make sure DJL Stream is running under port 8080.

The address is printed when the tunnel opens and works for 60 minutes. To use another port, or a domain you have set up at localhost.run, set `PORT` or `DOMAIN`:

```bash
PORT=8241 ./test/test-local.sh
DOMAIN=me.example.com ./test/test-local.sh
```
