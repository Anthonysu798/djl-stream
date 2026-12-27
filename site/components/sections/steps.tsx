import { Guard } from '@/components/ui/guard';
import { Section } from '@/components/ui/section';
import { Rail } from './steps/rail';
import { Terminal, Obs, Page } from './steps/visuals';
import { WithoutScripts } from './without-scripts';

export const Steps = () => (
  <Section
    id="how"
    title="From a download to on air"
    lead="Three steps on a computer or server of your own. There is no account to make first."
  >
    <WithoutScripts />
    <Guard>
      <Rail
        steps={[
          {
            title: 'Run it',
            text: 'Unpack the download and start the program, or run the container. The first start makes up an admin password and a stream key and shows them once. The site is on port 8080, the admin at /admin.',
            visual: <Terminal />,
          },
          {
            title: 'Connect OBS',
            text: 'In the stream settings, choose Custom, enter the address of your server and paste the stream key. Any software that sends RTMP works the same way.',
            visual: <Obs />,
          },
          {
            title: 'You are live',
            text: 'Start streaming. After a few seconds your channel at /main switches to the live picture, with chat beside it. Whoever signs up on your site gets a channel too, and a stream key of their own.',
            visual: <Page />,
          },
        ]}
      />
    </Guard>
  </Section>
);
