import { Section } from '@/components/ui/section';
import { Rail } from './steps/rail';
import { Terminal, Obs, Page } from './steps/visuals';

export const Steps = () => (
  <Section
    id="how"
    title="From a download to on air"
    lead="Three steps on a computer or server of your own. There is no account to make first."
  >
    <Rail
      steps={[
        {
          title: 'Run it',
          text: 'Unpack the download and start the program, or run the container. It opens a web page on port 8080 and waits for video on port 1935. The admin is at /admin.',
          visual: <Terminal />,
        },
        {
          title: 'Connect OBS',
          text: 'In the stream settings, choose Custom, enter the address of your server and paste a stream key from the admin. Any software that sends RTMP works the same way.',
          visual: <Obs />,
        },
        {
          title: 'You are live',
          text: 'Start streaming. After a few seconds your page switches to the live picture, with chat beside it. Send people the address and they can watch in their browser.',
          visual: <Page />,
        },
      ]}
    />
  </Section>
);
