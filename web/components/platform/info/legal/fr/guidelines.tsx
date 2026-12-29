import Link from 'next/link';
import { LegalDocument } from '../types';

export const guidelines: LegalDocument = {
  slug: 'guidelines',
  effective: '2026-12-28',
  description:
    'Ce qui est bienvenu dans les diffusions, les clavardages et les profils, et ce qui ne l’est pas.',
  intro: ({ site }) => (
    <p>
      Ces règles s’appliquent à tout ce qui se trouve sur {site}&nbsp;: les diffusions, les titres,
      les images, les profils et le clavardage. Le propriétaire d’une chaîne peut ajouter des règles
      plus strictes pour son clavardage, mais ne peut pas permettre ce qui est interdit ici.
    </p>
  ),
  sections: [
    {
      id: 'respect',
      title: 'Respectez les personnes',
      body: () => (
        <>
          <p>Discutez de ce que quelqu’un dit, et non de ce qu’il est. Il est interdit&nbsp;:</p>
          <ul>
            <li>
              de s’en prendre à des personnes en raison de leur origine, de leur couleur de peau, de
              leur religion, d’un handicap, de leur sexe, de leur genre, de leur orientation
              sexuelle, de leur âge ou d’une maladie, et de nier ou de minimiser l’Holocauste;
            </li>
            <li>
              de promouvoir les symboles et les slogans de groupes qui répandent la haine ou le
              terrorisme. Il est permis de les montrer pour informer, enseigner ou mettre en garde
              lorsque le contexte est clair;
            </li>
            <li>
              de harceler&nbsp;: insultes incessantes, envoi d’autres personnes sur la chaîne de
              quelqu’un pour la perturber, remarques sexuelles non désirées;
            </li>
            <li>
              de publier l’adresse, le numéro de téléphone, les documents ou les images privées de
              quelqu’un sans sa permission.
            </li>
          </ul>
        </>
      ),
    },
    {
      id: 'violence',
      title: 'Violence et danger',
      body: () => (
        <>
          <p>
            Ne menacez personne, n’appelez ni à la violence ni au terrorisme et n’en faites pas
            l’éloge. Ne diffusez pas de cruauté réelle envers des personnes ou des animaux, ni de
            blessures montrées pour choquer. L’actualité, les documentaires, les arts martiaux et
            les jeux sont permis lorsque le contexte est clair.
          </p>
          <p>
            N’expliquez pas comment fabriquer des armes ou des drogues, et ne faites rien pendant
            une diffusion qui puisse vous blesser gravement ou blesser d’autres personnes, comme
            conduire en lisant le clavardage.
          </p>
        </>
      ),
    },
    {
      id: 'self-harm',
      title: 'Automutilation',
      body: () => (
        <p>
          Ne montrez pas et n’encouragez pas le suicide, l’automutilation ou les troubles
          alimentaires. Vous pouvez parler de ce que vous avez vécu. Si vous ou une personne dans un
          clavardage êtes en danger, appelez immédiatement le numéro d’urgence de votre pays, puis
          signalez la chaîne ou le message.
        </p>
      ),
    },
    {
      id: 'minors',
      title: 'Protection des enfants',
      body: ({ contact }) => (
        <>
          <p>
            Le contenu sexuel mettant en scène des enfants, ou qui les présente de façon sexuelle,
            n’est jamais permis. Cela comprend les dessins et les images générées par un programme.
            Le compte est suspendu, et nous signalons le contenu aux autorités lorsque la loi
            l’exige ou le permet.
          </p>
          <p>
            Si vous voyez une telle chose, signalez la chaîne et dites où et quand c’était. Ne
            l’enregistrez pas et ne l’envoyez ni à nous ni à qui que ce soit, car cela peut
            constituer un crime en soi. Vous pouvez aussi prévenir le service de signalement ou la
            police de votre pays. Au Canada, ce service est{' '}
            <a href="https://www.cyberaide.ca">Cyberaide.ca</a>.
          </p>
          <p>
            Les adultes ne doivent pas chercher à entrer en contact privé avec des enfants
            rencontrés ici. Signalez-le en choisissant la raison «&nbsp;Enfants en danger&nbsp;» ou
            écrivez à {contact}.
          </p>
        </>
      ),
    },
    {
      id: 'sexual',
      title: 'Nudité et contenu sexuel',
      body: () => (
        <>
          <p>
            La pornographie, les actes sexuels et les offres de services sexuels sont interdits. La
            nudité est permise lorsqu’elle n’est pas sexuelle, par exemple dans l’art, l’allaitement
            ou l’éducation. Dans ce cas, indiquez que la chaîne est réservée aux adultes.
          </p>
          <p>
            Ne montrez jamais d’images de nudité ou d’images sexuelles d’une personne qui n’y a pas
            consenti, et ne menacez pas de le faire. Cela vaut aussi pour les images qu’un programme
            a créées et qui ressemblent à une personne réelle. Si cela vous arrive, signalez-le ou
            écrivez-nous. Nous nous en occupons avant toute autre chose.
          </p>
        </>
      ),
    },
    {
      id: 'mature',
      title: 'Contenu pour adultes',
      body: () => (
        <p>
          Certains sujets ne conviennent pas à tout le monde, par exemple les jeux conçus pour les
          adultes, un langage constamment grossier, l’alcool ou les sujets crus. Avant de diffuser,
          indiquez dans votre tableau de bord créateur que votre chaîne est réservée aux adultes,
          pour que les spectateurs le sachent. Cette mention ne permet rien de ce que ces règles
          interdisent.
        </p>
      ),
    },
    {
      id: 'rights',
      title: 'Les œuvres des autres',
      body: () => (
        <p>
          Ne diffusez que ce que vous avez créé ou ce que vous avez la permission de diffuser. Cela
          vaut aussi pour la musique de fond, les films, les séries et le sport. La page sur le{' '}
          <Link href="/legal/copyright">droit d’auteur</Link> explique comment les titulaires de
          droits peuvent nous joindre.
        </p>
      ),
    },
    {
      id: 'honesty',
      title: 'Honnêteté',
      body: () => (
        <>
          <p>Ne trompez personne&nbsp;:</p>
          <ul>
            <li>
              ne vous faites pas passer pour une autre personne, une entreprise ou l’exploitant de
              ce site;
            </li>
            <li>
              ne faites pas la promotion d’arnaques, de faux concours ou de téléchargements
              nuisibles;
            </li>
            <li>dites-le lorsque quelqu’un vous paie pour montrer ou recommander quelque chose;</li>
            <li>choisissez un titre et une catégorie qui correspondent à votre diffusion.</li>
          </ul>
        </>
      ),
    },
    {
      id: 'spam',
      title: 'Messages indésirables et faux chiffres',
      body: () => (
        <p>
          N’inondez pas les clavardages, ne faites pas de publicité sans demander sur des chaînes
          qui ne sont pas les vôtres, et n’utilisez ni robots ni comptes achetés pour obtenir des
          spectateurs, des abonnés, des messages ou des niveaux.
        </p>
      ),
    },
    {
      id: 'report',
      title: 'Comment signaler quelque chose',
      body: ({ contact }) => (
        <>
          <p>
            Ouvrez la chaîne et choisissez Signaler la chaîne. Pour un message dans un clavardage,
            ouvrez son menu et choisissez Signaler le message. Il faut un compte pour cela. Si vous
            n’en avez pas, écrivez à {contact}. Dites ce qui s’est passé et quand, car les
            diffusions ne sont pas enregistrées et il se peut que nous ne l’ayons pas vu. L’
            <Link href="/help/report-channel">aide</Link> en dit plus.
          </p>
          <p>
            Pour faire masquer un message, le plus rapide est de vous adresser aux modérateurs de la
            chaîne. Signalez-nous ce qui enfreint ces règles&nbsp;: nous examinons qui l’a écrit, et
            les modérateurs ne sont pas prévenus. Ne signalez pas une chaîne ou un message seulement
            parce que vous n’êtes pas d’accord.
          </p>
        </>
      ),
    },
    {
      id: 'consequences',
      title: 'Ce qui se passe ensuite',
      body: () => (
        <p>
          Ce sont des personnes qui décident des signalements, et non un programme. Selon la
          gravité, nous ne faisons rien, nous écrivons au propriétaire ou nous suspendons le compte,
          ce qui met aussi fin à la diffusion. Dans les cas les plus graves, comme le contenu sexuel
          mettant en scène des enfants ou les menaces sérieuses, nous suspendons le compte
          immédiatement et sans avertissement. Les{' '}
          <Link href="/legal/terms#measures">conditions d’utilisation</Link> expliquent comment vous
          pouvez contester une décision.
        </p>
      ),
    },
  ],
};
