import Link from 'next/link';
import { LegalDocument } from './types';

export const guidelines: LegalDocument = {
  slug: 'guidelines',
  effective: '2026-12-28',
  description: 'What is welcome in streams, chats and profiles, and what is not.',
  intro: ({ site }) => (
    <p>
      These rules apply to everything on {site}: streams, titles, pictures, profiles and chat. The
      owner of a channel can add stricter rules for its chat, but can’t allow what is forbidden
      here.
    </p>
  ),
  sections: [
    {
      id: 'respect',
      title: 'Treat people as people',
      body: () => (
        <>
          <p>Argue about what somebody says, not about what somebody is. Not allowed are:</p>
          <ul>
            <li>
              attacks on people because of their origin, skin color, religion, disability, sex,
              gender, sexual orientation, age or illness, and denying or playing down the Holocaust;
            </li>
            <li>
              symbols and slogans of groups that spread hate or terror, when they are promoted. To
              show them in order to report, teach or warn is fine when the context is clear;
            </li>
            <li>
              harassment: insults without end, sending others to somebody’s channel to disturb it,
              unwanted sexual remarks;
            </li>
            <li>
              publishing somebody’s address, phone number, documents or private pictures without
              their permission.
            </li>
          </ul>
        </>
      ),
    },
    {
      id: 'violence',
      title: 'Violence and danger',
      body: () => (
        <>
          <p>
            Don’t threaten people, call for violence or terror, or praise them. Don’t stream real
            cruelty to people or animals, or injuries shown to shock. News, documentaries, martial
            arts and games are fine when the context is clear.
          </p>
          <p>
            Don’t explain how to make weapons or drugs, and don’t do things in a stream that can
            seriously hurt you or others, such as driving while you read the chat.
          </p>
        </>
      ),
    },
    {
      id: 'self-harm',
      title: 'Self-harm',
      body: () => (
        <p>
          Don’t show or encourage suicide, self-harm or eating disorders. Talking about your own
          experience is allowed. If you or somebody in a chat is in danger, call the emergency
          number of your country now, and report the channel or the message after that.
        </p>
      ),
    },
    {
      id: 'minors',
      title: 'Protection of children',
      body: ({ contact }) => (
        <>
          <p>
            Sexual content with children, or that presents children in a sexual way, is never
            allowed. That includes drawings and generated pictures. The account is suspended, and we
            report it to the authorities where the law asks for it or allows it.
          </p>
          <p>
            If you see something like this, report the channel and say where and when it was. Don’t
            save it and don’t send it to us or to anybody else, because that can be a crime in
            itself. You can also tell the hotline or the police in your country. In Canada the
            hotline is <a href="https://www.cybertip.ca">Cybertip.ca</a>.
          </p>
          <p>
            Adults may not try to get into private contact with children they met here. Report it
            with the reason “Children in danger”, or write to {contact}.
          </p>
        </>
      ),
    },
    {
      id: 'sexual',
      title: 'Nudity and sexual content',
      body: () => (
        <>
          <p>
            Pornography, sexual acts and offers of sexual services are not allowed. Nudity is
            allowed where it is not sexual, for example in art, when breastfeeding or in education.
            Mark the channel as for adults only in that case.
          </p>
          <p>
            Never show naked or sexual pictures of somebody who did not agree to that, and don’t
            threaten to. This also goes for pictures that a program made to look like a real person.
            If it happens to you, report it or write to us. We deal with that before anything else.
          </p>
        </>
      ),
    },
    {
      id: 'mature',
      title: 'Content for adults',
      body: () => (
        <p>
          Some topics are not for everybody, for example games made for adults, strong language all
          the time, alcohol or graphic subjects. Mark your channel as for adults only in your
          creator dashboard before you go live, so that viewers know. The mark does not make
          anything allowed that these rules forbid.
        </p>
      ),
    },
    {
      id: 'rights',
      title: 'Other people’s work',
      body: () => (
        <p>
          Only stream what you made or have permission for. That includes music in the background,
          films, series and sports. The page about <Link href="/legal/copyright">copyright</Link>{' '}
          says how rights holders can reach us.
        </p>
      ),
    },
    {
      id: 'honesty',
      title: 'Honesty',
      body: () => (
        <>
          <p>Don’t mislead people:</p>
          <ul>
            <li>don’t pretend to be another person, a company or the operator of this site;</li>
            <li>don’t promote scams, fake giveaways or harmful downloads;</li>
            <li>say so when somebody pays you to show or recommend something;</li>
            <li>choose a title and a category that fit your stream.</li>
          </ul>
        </>
      ),
    },
    {
      id: 'spam',
      title: 'Spam and fake numbers',
      body: () => (
        <p>
          Don’t flood chats, don’t advertise in channels that are not yours without asking, and
          don’t use bots or bought accounts for viewers, followers, messages or levels.
        </p>
      ),
    },
    {
      id: 'report',
      title: 'How to report something',
      body: ({ contact }) => (
        <>
          <p>
            Open the channel and choose Report channel. For a message in a chat, open its menu and
            choose Report message. You need an account for that. Without one, write to {contact}.
            Say what happened and when, because streams are not recorded and we may not have seen
            it. More is in the <Link href="/help/report-channel">help</Link>.
          </p>
          <p>
            The moderators of a channel are the fastest way to have a message hidden. Report to us
            what breaks these rules: we look at who wrote it, and the moderators are not told.
            Please don’t report channels or messages only because you disagree with them.
          </p>
        </>
      ),
    },
    {
      id: 'consequences',
      title: 'What happens then',
      body: () => (
        <p>
          People decide about reports, not a program. Depending on how serious it is, we do nothing,
          write to the owner, or suspend the account, which also ends the stream. For the worst
          cases, such as sexual content with children or threats that are meant seriously, we
          suspend at once and without a warning. The <Link href="/legal/terms#measures">terms</Link>{' '}
          say how you can object.
        </p>
      ),
    },
  ],
};
