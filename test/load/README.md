# Tests

## Load Tests

1. Install [artillery](https://artillery.io/) with npm.
1. Install `artillery-plugin-hls` for the video test.
1. Start an instance of the server on localhost.
1. `artillery run httpGetTest.yaml` for endpoint load tests.
1. `artillery run hls.yaml` for video load tests.
1. `npm install && npm install --no-save node-fetch@2`, then `node chatLoadTest.js`, for chat load tests.

