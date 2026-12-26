import { allPages, introduction } from '@/lib/docs/content';
import { groups } from '@/lib/docs/map';
import { absolute, dockerCommand, releases, site } from '@/lib/site';

export const dynamic = 'force-static';

const file = (path: string) => `${site.repo}/blob/develop/${path}`;

// See https://llmstxt.org
export const GET = () => {
  allPages();
  const text = [
    `# ${site.name}`,
    `> ${site.description}`,
    `Version ${site.version}. Runs on Linux and macOS, and in Docker. It needs ffmpeg, which the container image includes. Port 8080 serves the site, the channel of the site itself at \`/main\`, the channels of people who sign up at \`/<username>\`, the admin at \`/admin\` and the video. Port 1935 takes the broadcast over RTMP at \`rtmp://your-server:1935/live\`.`,
    `Run it with Docker:\n\n\`\`\`bash\n${dockerCommand}\n\`\`\``,
    `The links below lead to Markdown copies of the documentation. The page for people is at the same address without \`index.md\`. ${introduction()}`,
    ...groups.map(
      ({ title, pages }) =>
        `## ${title}\n\n${pages
          .map(
            ({ slug, title: name, description }) =>
              `- [${name}](${absolute(`/docs/${slug}/index.md`)}): ${description}`,
          )
          .join('\n')}`,
    ),
    `## Optional\n\n${[
      `- [Source code](${site.repo}): the server in Go and the web interface in TypeScript, under the MIT license.`,
      `- [Releases](${releases}): downloads for Linux and macOS.`,
      `- [API description](${file('openapi.yaml')}): OpenAPI file for the HTTP API.`,
      `- [Federation](${file('FEDERATION.md')}): how the server talks to Mastodon and other ActivityPub servers.`,
      `- [Contributing](${file('CONTRIBUTING.md')}): how to build, test and send a change.`,
    ].join('\n')}`,
  ].join('\n\n');
  return new Response(`${text}\n`, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
};
