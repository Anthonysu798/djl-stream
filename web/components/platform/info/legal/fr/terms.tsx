import Link from 'next/link';
import { LegalDocument } from '../types';

export const terms: LegalDocument = {
  slug: 'terms',
  effective: '2026-12-28',
  description:
    'Ce que vous acceptez lorsque vous regardez, clavardez ou diffusez en direct sur ce site.',
  intro: ({ site, operator }) => (
    <p>
      {site} est un site de vidéo en direct. Il est exploité par {operator} («&nbsp;nous&nbsp;»).
      Les présentes conditions constituent l’entente entre vous et nous. En utilisant le site, vous
      les acceptez. Si vous ne les acceptez pas, veuillez ne pas utiliser le site.
    </p>
  ),
  sections: [
    {
      id: 'age',
      title: 'Qui peut utiliser le site',
      body: () => (
        <>
          <p>
            Vous devez avoir au moins 14 ans pour avoir un compte. Si la loi de l’endroit où vous
            vivez exige un âge plus élevé pour accepter un service comme celui-ci, c’est cet âge qui
            s’applique.
          </p>
          <p>
            Si vous n’êtes pas majeur là où vous vivez, lisez ces conditions avec un parent ou un
            tuteur avant de vous inscrire, et ne vous inscrivez que s’il est d’accord. Nous vous
            demandons de le faire, mais nous ne le vérifions pas, pas plus que votre âge. Les
            parents qui donnent leur accord devraient savoir ce que leur enfant fait ici&nbsp;: les
            chaînes et les clavardages sont publics.
          </p>
        </>
      ),
    },
    {
      id: 'account',
      title: 'Votre compte',
      body: () => (
        <>
          <p>
            Tout le monde peut regarder sans compte. Pour suivre des chaînes, écrire dans leur
            clavardage ou diffuser, il en faut un. Lorsque vous vous inscrivez&nbsp;:
          </p>
          <ul>
            <li>
              utilisez une adresse courriel qui vous appartient, car c’est elle qui vous permet de
              retrouver l’accès à votre compte;
            </li>
            <li>
              choisissez un nom d’utilisateur qui ne vous fait pas passer pour quelqu’un d’autre;
            </li>
            <li>gardez pour vous votre mot de passe et votre clé de diffusion (clé de stream).</li>
          </ul>
          <p>
            Vous êtes responsable de ce qui se passe au moyen de votre compte. Si vous croyez que
            quelqu’un d’autre y a eu accès, changez votre mot de passe, ce qui met fin à la session
            de tous les autres navigateurs, et remplacez votre clé de diffusion.
          </p>
          <p>
            Les comptes sont destinés à des personnes. N’en créez pas à l’aide d’un script et n’en
            vendez pas.
          </p>
        </>
      ),
    },
    {
      id: 'your-content',
      title: 'Ce que vous diffusez et écrivez',
      body: () => (
        <>
          <p>
            Vos diffusions, vos messages, vos images et votre profil restent à vous. Vous nous
            permettez de les recevoir, de les stocker, de les convertir, de les copier et de les
            montrer, partout dans le monde et gratuitement, dans la mesure nécessaire au
            fonctionnement du site. Cela comprend, par exemple, la création de versions réduites de
            votre vidéo pour les connexions lentes et d’une image d’aperçu de votre diffusion en
            direct. Cette permission prend fin lorsque le contenu est supprimé du site.
          </p>
          <p>
            Vous nous assurez que vous avez le droit de nous donner cette permission. En
            particulier&nbsp;:
          </p>
          <ul>
            <li>
              vous avez les droits nécessaires sur tout ce que contient votre diffusion, y compris
              la musique, les films, les jeux et les événements sportifs produits par d’autres;
            </li>
            <li>
              les personnes reconnaissables dans votre diffusion y consentent lorsque la loi
              l’exige;
            </li>
            <li>
              ce que vous dites des autres n’est pas de la diffamation et ne viole ni une promesse
              ni une ordonnance d’un tribunal de garder quelque chose secret;
            </li>
            <li>
              votre contenu respecte la loi et les{' '}
              <Link href="/legal/guidelines">règles de la communauté</Link>.
            </li>
          </ul>
          <p>
            Le site ne conserve pas d’enregistrement des chaînes de ses utilisateurs. Les
            spectateurs peuvent tout de même enregistrer ce qu’ils voient, et nous ne pouvons pas
            l’empêcher.
          </p>
        </>
      ),
    },
    {
      id: 'rules',
      title: 'Ce qui est interdit',
      body: () => (
        <>
          <p>
            Les <Link href="/legal/guidelines">règles de la communauté</Link> font partie des
            présentes conditions. De plus, vous ne pouvez pas&nbsp;:
          </p>
          <ul>
            <li>enfreindre la loi au moyen du site ni aider d’autres personnes à le faire;</li>
            <li>
              gonfler le nombre de spectateurs ou d’abonnés, ou les niveaux, à l’aide de scripts ou
              de comptes achetés;
            </li>
            <li>
              contourner un bannissement, une suspension ou une limite, par exemple au moyen d’un
              autre compte;
            </li>
            <li>attaquer le site, chercher à y pénétrer sans notre permission ou le surcharger;</li>
            <li>recueillir des données sur les personnes qui utilisent le site.</li>
          </ul>
          <p>
            Les lecteurs vidéo, les habillages et les autres programmes qui utilisent l’interface
            publique du site sont permis, pourvu qu’ils en respectent les limites.
          </p>
        </>
      ),
    },
    {
      id: 'channels',
      title: 'Les chaînes et leurs propriétaires',
      body: () => (
        <>
          <p>
            Le propriétaire d’une chaîne décide qui modère son clavardage et qui peut y écrire. Un
            bannissement du clavardage est une décision de cette chaîne, et non la nôtre.
          </p>
          <p>
            Les diffusions et les messages proviennent de leurs auteurs. Nous ne les vérifions pas
            avant qu’ils soient montrés, et ils n’expriment pas notre opinion. Si quelque chose ici
            est contraire à la loi ou porte atteinte à vos droits,{' '}
            <Link href="/legal/guidelines#report">dites-le-nous</Link>. Nous l’examinons dès que
            nous en avons connaissance.
          </p>
          <p>
            Les niveaux, les points d’expérience et les séries sont un jeu. Ils n’ont aucune valeur
            monétaire et ne peuvent être ni vendus ni cédés. Nous pouvons modifier leur
            fonctionnement.
          </p>
        </>
      ),
    },
    {
      id: 'measures',
      title: 'Ce que nous faisons lorsque quelqu’un enfreint les règles',
      body: ({ contact }) => (
        <>
          <p>
            Nous pouvons vous demander de modifier quelque chose, suspendre votre compte pour un
            certain temps ou définitivement, et le supprimer. Une suspension met immédiatement fin à
            la diffusion. Tant qu’elle dure, personne ne peut se connecter au compte, et sa chaîne
            n’est pas affichée. Nous choisissons une mesure proportionnée et tenons compte de la
            gravité des faits, de leur répétition et de leur caractère intentionnel ou non.
          </p>
          <p>
            Nous pouvons aussi bloquer des réseaux et des domaines de courriel, afin que personne ne
            s’inscrive ni ne diffuse à partir de là, et conserver un{' '}
            <Link href="/legal/privacy#records">dossier</Link> sur un compte pendant une durée
            limitée.
          </p>
          <p>
            Si vous croyez que nous avons eu tort, écrivez à {contact} et expliquez pourquoi. Une
            personne réexaminera la décision.
          </p>
        </>
      ),
    },
    {
      id: 'ending',
      title: 'Votre départ et la fin du service',
      body: () => (
        <>
          <p>
            Vous pouvez supprimer votre compte dans vos paramètres, à tout moment et sans donner de
            raison. La <Link href="/legal/privacy#retention">politique de confidentialité</Link>{' '}
            indique ce qui est supprimé et quand.
          </p>
          <p>
            Nous pouvons modifier le site, limiter le nombre de chaînes en direct en même temps ou
            fermer le site. Si nous le fermons, nous l’annonçons ici suffisamment à l’avance lorsque
            c’est possible, pour que vous puissiez copier ce que vous voulez garder.
          </p>
        </>
      ),
    },
    {
      id: 'price',
      title: 'Prix',
      body: () => (
        <p>
          Le site est gratuit. Rien n’y est vendu&nbsp;: il n’y a ni abonnement payant, ni fonction
          payante, ni paiement entre utilisateurs.
        </p>
      ),
    },
    {
      id: 'warranty',
      title: 'Aucune promesse que tout fonctionne toujours',
      body: () => (
        <p>
          Nous prenons soin du site, mais nous l’offrons tel quel. Il peut avoir des défauts, être
          interrompu ou perdre des données. Ne vous y fiez pas là où une panne causerait un
          préjudice, et gardez votre propre copie de tout ce qui compte pour vous. Les droits que la
          loi vous accorde et qui ne peuvent pas être exclus, par exemple à titre de consommateur,
          demeurent inchangés.
        </p>
      ),
    },
    {
      id: 'liability',
      title: 'Responsabilité',
      body: () => (
        <>
          <p>
            <strong>
              Si vous êtes un consommateur au Québec, les deux paragraphes suivants ne s’appliquent
              pas à vous.
            </strong>
          </p>
          <p>
            Dans la mesure permise par la loi, nous ne sommes pas responsables du préjudice
            indirect, de la perte de profits ou de données, ni de ce que font ou disent les
            utilisateurs du site.
          </p>
          <p>
            Si quelqu’un présente une réclamation contre nous en raison de ce que vous avez diffusé,
            écrit ou fait ici en violation des présentes conditions, vous en assumez les frais
            raisonnables, dans la mesure où vous êtes responsable de la violation.
          </p>
          <p>
            Rien dans les présentes conditions ne limite la responsabilité en cas de faute
            intentionnelle ou de faute lourde, de préjudice corporel ou d’une atteinte à la vie ou à
            la santé, ni dans aucun autre cas où la loi ne permet pas de la limiter.
          </p>
        </>
      ),
    },
    {
      id: 'changes',
      title: 'Modification des présentes conditions',
      body: () => (
        <>
          <p>
            Nous pouvons modifier ce que les présentes conditions prévoient au sujet des comptes, du
            contenu, des règles, des chaînes, des niveaux, de ce que nous faisons en cas de
            violation et du fonctionnement du site, par exemple lorsque le site ou la loi change. La
            date en haut de la page indique depuis quand elles s’appliquent.
          </p>
          <p>
            Si une modification augmente vos obligations ou réduit les nôtres, nous écrivons à
            toutes les personnes qui ont un compte au moins 30 jours avant son entrée en
            vigueur&nbsp;: par un courriel à l’adresse qu’elles ont confirmée, et par un avis sur le
            site pour celles qui n’en ont pas confirmé. Nous montrons alors l’ancien et le nouveau
            texte et indiquons à partir de quand le nouveau s’applique. Si vous n’êtes pas d’accord,
            vous pouvez supprimer votre compte, sans frais, jusqu’à 30 jours après cette date.
            Lorsque la loi exige une telle annonce, une modification que nous n’avons pas annoncée
            de cette façon ne peut pas vous être opposée.
          </p>
        </>
      ),
    },
    {
      id: 'law',
      title: 'Droit applicable et différends',
      body: ({ law, contact }) => (
        <>
          <p>
            <strong>
              Si vous êtes un consommateur au Québec, c’est le droit du Québec qui s’applique aux
              présentes conditions, et non le droit mentionné dans la phrase suivante.
            </strong>{' '}
            Les présentes conditions sont régies par {law}. Si vous êtes un consommateur, vous
            conservez aussi la protection du droit de la province ou du pays où vous vivez, et vous
            pouvez vous y adresser aux tribunaux.
          </p>
          <p>
            Rien ici ne vous oblige à recourir à l’arbitrage ni ne vous empêche d’exercer une action
            collective ou d’y participer.
          </p>
          <p>
            Si une partie des présentes conditions n’est pas valide, le reste s’applique quand même.
            Veuillez d’abord écrire à {contact}. La plupart des problèmes peuvent être réglés sans
            tribunal.
          </p>
          <p>
            Les présentes conditions et les autres pages juridiques existent en anglais et en
            français. Si les deux versions diffèrent, c’est celle qui vous est la plus favorable qui
            s’applique.
          </p>
        </>
      ),
    },
    {
      id: 'contact',
      title: 'Nous joindre',
      body: ({ operator, address, contact }) => (
        <p>
          Le site est exploité par {operator}
          {address && `, ${address}`}. Écrivez à {contact}.
        </p>
      ),
    },
  ],
};
