# DJL Stream Web Frontend

The DJL Stream web frontend is a [Next.js](https://nextjs.org/) project with [React](https://reactjs.org/) components, [TypeScript](https://www.typescriptlang.org/), [Sass](https://sass-lang.com/) styling, using [Ant Design](https://ant.design/) UI components.

## Getting Started

**First**, install the dependencies.

`npm install --include=dev`

## Components and Styles

You can start the [Storybook](https://storybook.js.org/) UI for exploring, testing, and developing components by running:

`npm run storybook`

This allows for components to be made available without the need of the server to be running and changes to be made in
isolation.

## Contribute

1. Find the component in the Storybook sidebar and read its `Docs` tab.
1. Follow the design system in [DESIGN.md](../DESIGN.md).
1. Keep the component standalone, with a story beside it.

See the extra how-to guide for components here: [Components How-to](./components/_COMPONENT_HOW_TO.md).

### Run the web project

Make sure you're running an instance of DJL Stream on localhost:8080, as your copy of the admin will look to use that as the API.

**Next**, start the web project with npm.

`npm run dev`

### Update the project

Pages are the `.tsx` files in `pages/`. The browser updates as you edit them.

A new file in `pages/` gets a route with the same name.

The site is exported as static files, so request data from the API in the browser, in an effect, and not in `getStaticProps`, which runs at build time.

The API endpoints are in [openapi.yaml](../openapi.yaml).

### Admin Authentication

The pages under `/admin` require authentication to make API calls.

Auth: HTTP Basic

- **Username:** `admin`
- **Password:** your **admin** password (not your stream key)

> **Note:** your **stream key** is only used by your streaming software to publish video; it is _not_ your admin password.

### Learn More

To learn more about Next.js, take a look at the following resources:

- [Next.js Documentation](https://nextjs.org/docs) - learn about Next.js features and API.
- [Learn Next.js](https://nextjs.org/learn) - an interactive Next.js tutorial.
