# DJL Stream Product Definition

## Why

A stable description of the goals and the people we build for guides decisions and features. Changing it means a change of direction. [PRODUCT.md](../PRODUCT.md) has the short version that design work starts from, and the [platform design](superpowers/specs/2026-12-24-multi-user-platform-design.md) says how it is built.

## Vision

> A live streaming platform that a community can run itself.

## Primary Goals

- Useful out of the box, and running within minutes.
- Self-contained: one program and one database, on one machine.
- Open to people who only want to watch, chat or stream and never see the server.
- Safe to open to strangers: bots, spam and abuse are dealt with on the server, without a third-party service.
- Usable in every widely spoken language.
- Easy to integrate: the public API, embeds, webhooks and plugins of the server's own channel stay as they are.
- Free of advertising, tracking and payments.

## Primary Users

### The Creator

Somebody who streams as a hobby, a project or a job, on a channel of the site.

**Needs**: to be live within minutes, to be found, to know that the stream is fine, a chat that stays pleasant, and people who come back.

**Pains**: setup that only experts understand, chats full of bots, a refused stream without a reason, rules that nobody explains.

### The Viewer

Somebody who watches, and often but not always takes part in chat.

**Needs**: good video on any connection, to see what is on right now, channels to follow, and a chat worth reading.

**Pains**: an account that is asked for too early, not knowing which rules hold, spam.

### The Operator

The person or group that runs the site for a community, a school, a label or an event.

**Needs**: control over who can join and how much the server carries, reports that can be handled in minutes, full ownership of the data, and no surprises after an upgrade.

**Pains**: abuse, legal duties, unclear load, many moving parts.

## Secondary Users

### The Moderator

Helps the owner of a channel. Every action has to be quick, and possible to take back.

### The Integrator

Adds live video to an existing product, mostly through the server's own channel: embeds, the API, webhooks and private streams.

## Not Goals

- Payments, subscriptions, gifted currency, direct messages, native apps and clips.
- One site on several servers, or federation for every channel.
- Competing for size. A site is as large as its community and its server.
