// Solves the proof of work that sign-up asks for: finds the number whose SHA-256
// together with the salt is the challenge. A worker, so that typing never
// stutters. Started by components/platform/account/proof.ts.
//
// The hash is here because crypto.subtle is missing on plain http, and because
// waiting for a promise per number takes longer than the hashing itself.
(function () {
  // The first 32 bits of the fractional parts of the cube roots of the first 64
  // primes, and of the square roots of the first 8.
  var ROUND = new Int32Array(64);
  var START = new Uint32Array(8);
  for (var candidate = 2, found = 0; found < 64; candidate++) {
    var isPrime = true;
    for (var divisor = 2; divisor * divisor <= candidate; divisor++) {
      if (candidate % divisor === 0) isPrime = false;
    }
    if (isPrime) {
      if (found < 8) START[found] = (Math.sqrt(candidate) % 1) * 4294967296;
      ROUND[found] = Math.floor((Math.cbrt(candidate) % 1) * 4294967296);
      found++;
    }
  }

  var words = new Int32Array(64);

  function rotate(value, bits) {
    return (value >>> bits) | (value << (32 - bits));
  }

  function addBlock(state, block, offset) {
    for (var i = 0; i < 16; i++) {
      var at = offset + i * 4;
      words[i] = (block[at] << 24) | (block[at + 1] << 16) | (block[at + 2] << 8) | block[at + 3];
    }
    for (i = 16; i < 64; i++) {
      var x = words[i - 15];
      var y = words[i - 2];
      words[i] =
        words[i - 16] +
        words[i - 7] +
        (rotate(x, 7) ^ rotate(x, 18) ^ (x >>> 3)) +
        (rotate(y, 17) ^ rotate(y, 19) ^ (y >>> 10));
    }
    var a = state[0];
    var b = state[1];
    var c = state[2];
    var d = state[3];
    var e = state[4];
    var f = state[5];
    var g = state[6];
    var h = state[7];
    for (i = 0; i < 64; i++) {
      var one =
        (h +
          (rotate(e, 6) ^ rotate(e, 11) ^ rotate(e, 25)) +
          ((e & f) ^ (~e & g)) +
          ROUND[i] +
          words[i]) |
        0;
      var two =
        ((rotate(a, 2) ^ rotate(a, 13) ^ rotate(a, 22)) + ((a & b) ^ (a & c) ^ (b & c))) | 0;
      h = g;
      g = f;
      f = e;
      e = (d + one) | 0;
      d = c;
      c = b;
      b = a;
      a = (one + two) | 0;
    }
    state[0] += a;
    state[1] += b;
    state[2] += c;
    state[3] += d;
    state[4] += e;
    state[5] += f;
    state[6] += g;
    state[7] += h;
  }

  // Returns the text ready for hashing, with room for some more digits.
  function prepare(text) {
    var bytes = new TextEncoder().encode(text);
    var buffer = new Uint8Array(((bytes.length + 82) >> 6) << 6);
    buffer.set(bytes);
    return { buffer: buffer, length: bytes.length };
  }

  var state = new Uint32Array(8);

  // Hashes the first bytes of the buffer into state, and leaves them alone.
  function hash(buffer, length) {
    var end = ((length + 72) >> 6) << 6;
    buffer.fill(0, length);
    buffer[length] = 128;
    // The length in bits. Nothing here comes near 65536 of them.
    buffer[end - 2] = (length * 8) >> 8;
    buffer[end - 1] = length * 8;
    state.set(START);
    for (var offset = 0; offset < end; offset += 64) addBlock(state, buffer, offset);
  }

  function hex() {
    return Array.from(state, function (word) {
      return word.toString(16).padStart(8, '0');
    }).join('');
  }

  function sha256(text) {
    var prepared = prepare(text);
    hash(prepared.buffer, prepared.length);
    return hex();
  }

  // Returns -1 when no number fits.
  function solve(proof) {
    var salt = prepare(proof.salt);
    var firstWord = parseInt(proof.challenge.slice(0, 8), 16);
    for (var number = 0; number <= proof.maxNumber; number++) {
      var digits = String(number);
      for (var i = 0; i < digits.length; i++) {
        salt.buffer[salt.length + i] = digits.charCodeAt(i);
      }
      hash(salt.buffer, salt.length + digits.length);
      if (state[0] === firstWord && hex() === proof.challenge) return number;
    }
    return -1;
  }

  self.onmessage = function (event) {
    self.postMessage(solve(event.data));
  };

  // For the tests.
  self.djlProof = { sha256: sha256, solve: solve };
})();
