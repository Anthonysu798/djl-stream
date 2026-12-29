import Link from 'next/link';
import { LegalDocument } from '../types';

export const copyright: LegalDocument = {
  slug: 'copyright',
  effective: '2026-12-28',
  description:
    'Comment nous dire qu’une diffusion utilise votre œuvre sans permission, et ce que nous faisons.',
  intro: ({ site }) => (
    <p>
      Sur {site}, on ne peut diffuser que ce que l’on a créé ou ce que l’on a la permission de
      diffuser. Si votre œuvre est utilisée ici sans permission, dites-le-nous, et nous examinerons
      la situation.
    </p>
  ),
  sections: [
    {
      id: 'quick',
      title: 'Pendant une diffusion en direct',
      body: () => (
        <p>
          Le moyen le plus rapide est un signalement&nbsp;: ouvrez la chaîne, choisissez Signaler la
          chaîne, puis la raison «&nbsp;Utilise l’œuvre d’autrui sans permission&nbsp;». Dites de
          quelle œuvre il s’agit et qu’elle est à vous. Il faut un compte pour cela. Un signalement
          n’est destiné qu’à nous&nbsp;: nous ne le transmettons pas. Si vous voulez que le
          propriétaire de la chaîne reçoive votre réclamation, envoyez un avis comme il est décrit
          ci-dessous.
        </p>
      ),
    },
    {
      id: 'notice',
      title: 'Ce qu’un avis doit contenir',
      body: ({ contact }) => (
        <>
          <p>
            Utilisez <Link href="/legal/copyright-notice">le formulaire</Link>, pour lequel il ne
            faut pas de compte, ou écrivez à {contact}. Un avis doit indiquer&nbsp;:
          </p>
          <ol>
            <li>
              votre nom, votre adresse et un autre moyen de vous joindre, ainsi que le nom de la
              personne pour qui vous agissez, si ce n’est pas en votre propre nom;
            </li>
            <li>de quelle œuvre il s’agit, avec un lien vers l’original s’il y en a un;</li>
            <li>
              quel droit vous avez sur elle, par exemple que vous êtes titulaire du droit d’auteur;
            </li>
            <li>l’adresse de la chaîne;</li>
            <li>ce qui y a été fait de l’œuvre sans votre permission;</li>
            <li>
              la date et l’heure de la diffusion, avec le fuseau horaire, puisque les chaînes de ce
              site ne sont pas enregistrées.
            </li>
          </ol>
          <p>
            N’incluez ni offre de règlement, ni demande d’argent ou de renseignements personnels, ni
            lien vers de telles choses. Selon le droit canadien, un avis qui en contient n’est pas
            valide, et nous ne le transmettons pas.
          </p>
          <p>
            Si vous agissez en vertu du droit des États-Unis, écrivez-nous au lieu d’utiliser le
            formulaire et ajoutez une déclaration selon laquelle vous croyez de bonne foi que
            l’utilisation n’est pas permise par le titulaire, son mandataire ou la loi; une
            déclaration selon laquelle l’avis est exact et, sous peine de parjure, que vous êtes
            autorisé à agir pour le titulaire; et votre signature. Votre nom tapé suffit.
          </p>
          <p>
            Demandez-vous si l’utilisation peut être permise, par exemple à des fins de critique, de
            communication des nouvelles, d’éducation ou de parodie. Quiconque envoie sciemment un
            faux avis peut être responsable du préjudice causé lorsque la loi le prévoit.
          </p>
        </>
      ),
    },
    {
      id: 'action',
      title: 'Ce que nous faisons d’un avis',
      body: () => (
        <>
          <p>
            Lorsqu’un avis contient tout ce qui figure dans la liste ci-dessus, nous le transmettons
            au propriétaire de la chaîne dès que possible et nous vous disons que nous l’avons fait.
            Si nous ne pouvons pas le transmettre, nous vous disons pourquoi. C’est gratuit. Le
            propriétaire voit l’avis en entier, y compris votre nom et votre adresse.
          </p>
          <p>
            Nous conservons aussi un registre indiquant à qui appartenait la chaîne, pendant six
            mois à compter du jour où nous avons reçu l’avis. Si vous vous adressez au tribunal à ce
            sujet et nous en informez dans ce délai, nous le conservons pendant un an à compter de
            ce même jour. Nous ne révélons l’identité de cette personne que si un tribunal l’ordonne
            ou si la loi l’exige. L’avis lui-même est supprimé après le même délai.
          </p>
          <p>
            Un avis est une allégation, et non un jugement. Nous l’examinons aussi nous-mêmes.
            Lorsqu’il nous convainc, nous demandons au propriétaire d’arrêter ou nous suspendons le
            compte, ce qui met fin à la diffusion et retire aussitôt du site la chaîne, ses images
            et ses textes. Nous respectons les ordonnances des tribunaux.
          </p>
        </>
      ),
    },
    {
      id: 'counter',
      title: 'Si vous avez reçu un avis',
      body: ({ contact }) => (
        <>
          <p>
            Un avis que nous vous avons transmis indique ce que quelqu’un prétend. Il ne signifie
            pas qu’un tribunal est d’accord, et vous n’êtes pas obligé d’y répondre. Si l’allégation
            est fondée, cessez d’utiliser l’œuvre. En cas de doute, consultez un avocat.
          </p>
          <p>
            Si nous vous avons demandé de retirer quelque chose ou si nous avons suspendu votre
            compte alors que vous aviez le droit d’utiliser l’œuvre, écrivez à {contact}. Dites de
            quoi il s’agissait, où cela se trouvait et pourquoi vous pouvez l’utiliser, par exemple
            en raison d’une licence, d’une permission, du fait que vous en êtes l’auteur ou d’une
            exception prévue par la loi. Nous réexaminons la situation et rétablissons le compte si
            nous avons eu tort.
          </p>
          <p>
            Si l’avis a été envoyé en vertu du droit des États-Unis, ajoutez aussi votre nom, votre
            adresse et votre numéro de téléphone, une déclaration sous peine de parjure selon
            laquelle vous croyez de bonne foi que nous avons agi par erreur, votre accord pour qu’un
            tribunal de votre lieu de résidence tranche, et votre signature. Nous transmettons le
            tout à la personne qui a envoyé l’avis et pouvons permettre de nouveau le contenu si
            elle ne s’adresse pas au tribunal dans les 14 jours ouvrables.
          </p>
        </>
      ),
    },
    {
      id: 'repeat',
      title: 'Violations répétées',
      body: () => (
        <p>
          Nous suspendons les comptes qui violent à répétition les droits d’autrui. Les avis qui se
          sont révélés erronés ne comptent pas.
        </p>
      ),
    },
    {
      id: 'music',
      title: 'La musique dans les diffusions',
      body: () => (
        <p>
          Un abonnement à un service de musique ou un disque acheté vous permet d’écouter, mais pas
          de diffuser. Les sets de DJ exigent une permission pour les compositions et pour les
          enregistrements, souvent auprès de sociétés différentes. Au Canada, la SOCAN représente
          les compositeurs et les éditeurs, et Ré:Sonne, les interprètes et les maisons de disques.
          Avant de diffuser, renseignez-vous sur ce qu’il vous faut, car les droits sur le contenu
          de votre diffusion sont votre responsabilité, comme le disent les{' '}
          <Link href="/legal/terms#your-content">conditions d’utilisation</Link>.
        </p>
      ),
    },
  ],
};
