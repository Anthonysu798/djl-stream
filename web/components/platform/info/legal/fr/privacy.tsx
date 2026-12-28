import Link from 'next/link';
import { LegalTable } from '../LegalTable';
import { LegalDocument } from '../types';

export const privacy: LegalDocument = {
  slug: 'privacy',
  effective: '2026-12-28',
  description:
    'Quels renseignements ce site conserve à votre sujet, pourquoi, combien de temps et qui peut les voir.',
  intro: ({ site, operator }) => (
    <>
      <p>
        Cette page indique quels renseignements personnels {site} traite. Le responsable en est{' '}
        {operator} («&nbsp;nous&nbsp;»).
      </p>
      <p>
        En bref&nbsp;: le site n’a ni publicité, ni service de mesure d’audience, ni traceur
        d’autres entreprises. Il conserve ce qu’il lui faut pour gérer votre compte et tenir les
        robots à distance. Nous ne vendons pas de renseignements.
      </p>
    </>
  ),
  sections: [
    {
      id: 'visitors',
      title: 'Lorsque vous visitez le site',
      body: () => (
        <>
          <p>
            Votre navigateur envoie votre adresse IP et son nom avec chaque requête. Le serveur en a
            besoin pour répondre. Il les utilise ainsi&nbsp;:
          </p>
          <ul>
            <li>
              <strong>Compter les spectateurs.</strong> Pendant que vous regardez une chaîne, le
              serveur garde votre adresse et votre navigateur en mémoire, afin qu’une seule
              connexion ne puisse pas se faire passer pour de nombreux spectateurs. Il les oublie
              environ une minute après votre départ. Si vous êtes connecté, il compte plutôt votre
              compte.
            </li>
            <li>
              <strong>Limites.</strong> Le nombre d’inscriptions, de mots de passe erronés, de
              recherches et d’actions semblables est limité pour chaque adresse. Ces compteurs ne
              sont eux aussi qu’en mémoire. Ils comptent pendant un jour au maximum et sont oubliés
              lorsqu’il faut de la place ou que le serveur redémarre.
            </li>
            <li>
              <strong>La chaîne du site.</strong> Pendant que vous y regardez une diffusion ou y
              clavardez, nous pouvons voir votre adresse, votre navigateur, l’heure de votre arrivée
              et, si nous avons installé une base de données à cette fin, le pays et la région
              auxquels l’adresse appartient. Cette base de données se trouve sur notre serveur.
              Votre adresse n’est envoyée nulle part pour cela. Si nous y bloquons une adresse, elle
              reste sur une liste jusqu’à ce que nous levions le blocage.
            </li>
            <li>
              <strong>Trouver les défauts.</strong> Le lecteur de la chaîne du site indique au
              serveur la qualité de lecture de la vidéo&nbsp;: vitesse, délai et erreurs. Le serveur
              s’en sert pour nous montrer des moyennes.
            </li>
            <li>
              <strong>Journal.</strong> Le serveur tient un journal des défauts, des diffusions qui
              commencent et se terminent, et des mots de passe erronés pour l’administration ou pour
              une diffusion privée. Il contient l’adresse d’où provenait une diffusion ou un mot de
              passe erroné, et peut contenir celle d’un visiteur lorsque le réseau placé devant le
              serveur n’est pas bien configuré. Pendant que nous cherchons un défaut, nous pouvons y
              faire noter chaque requête.
            </li>
          </ul>
        </>
      ),
    },
    {
      id: 'account',
      title: 'Lorsque vous avez un compte',
      body: () => (
        <>
          <p>Nous conservons&nbsp;:</p>
          <ul>
            <li>
              votre nom d’utilisateur, la date de votre inscription, votre adresse courriel et si
              vous l’avez confirmée. Si vous la changez, aussi la nouvelle adresse jusqu’à ce que
              vous la confirmiez;
            </li>
            <li>
              une empreinte à sens unique de votre mot de passe. Nous ne pouvons pas lire le mot de
              passe lui-même, et personne ne peut le retrouver à partir de là avec un effort
              raisonnable s’il est bon;
            </li>
            <li>
              votre image, votre bannière, votre description et vos liens, si vous en ajoutez. Les
              images sont enregistrées de nouveau sans données cachées, comme l’endroit où une photo
              a été prise;
            </li>
            <li>la langue et l’apparence que vous avez choisies;</li>
            <li>
              pour chaque navigateur connecté&nbsp;: son nom, l’adresse IP de sa dernière
              utilisation, et le moment de la connexion et de la dernière utilisation. Vous voyez
              cette liste dans vos paramètres;
            </li>
            <li>
              les chaînes que vous suivez, celles que vous modérez, et celles dont vous êtes banni,
              pourquoi et par qui;
            </li>
            <li>
              vos points d’expérience, votre série, ce que vous avez gagné quel jour, et les chaînes
              qui vous ont déjà donné des points parce que vous les suivez. Les jours vieux de plus
              d’une semaine sont supprimés lorsque vous réclamez votre prochaine récompense
              quotidienne;
            </li>
            <li>les signalements que vous envoyez, avec votre nom;</li>
            <li>quand et pourquoi nous avons suspendu votre compte, le cas échéant.</li>
          </ul>
          <p>
            Nous ne vous envoyons des courriels qu’au sujet de votre compte&nbsp;: des codes pour
            confirmer votre adresse ou pour choisir un nouveau mot de passe, et un mot à votre
            ancienne adresse lorsque quelqu’un la change. Nous n’envoyons pas de publicité.
          </p>
        </>
      ),
    },
    {
      id: 'chat',
      title: 'Lorsque vous clavardez',
      body: () => (
        <p>
          Les messages sont publics. Ils sont conservés avec votre compte et l’heure, puis supprimés
          après environ deux heures. Pour repérer le pourriel, le serveur compare les nouveaux
          messages à ceux de la dernière minute. Si vous clavardez sans compte sur la chaîne du
          site, il conserve les noms et la couleur que vous y recevez ou choisissez.
        </p>
      ),
    },
    {
      id: 'streaming',
      title: 'Lorsque vous diffusez',
      body: () => (
        <>
          <p>
            Votre vidéo est convertie et transmise à vos spectateurs. Seule la dernière partie d’une
            diffusion en direct se trouve sur le serveur, et elle est supprimée peu après la fin.
            Les chaînes des utilisateurs ne sont pas enregistrées.
          </p>
          <p>
            Nous conservons le titre, la catégorie, le début, la fin et le nombre de spectateurs de
            vos diffusions. Votre logiciel de diffusion nous transmet des détails techniques comme
            la résolution, le débit et le nom du programme. Le site les utilise pendant que vous
            êtes en direct. Le journal du programme qui convertit la vidéo peut les contenir plus
            longtemps.
          </p>
        </>
      ),
    },
    {
      id: 'who-sees',
      title: 'Qui peut voir quoi',
      body: () => (
        <LegalTable
          head={['Qui', 'Quoi']}
          rows={[
            [
              'Tout le monde',
              'Votre nom d’utilisateur, votre image, votre bannière, votre description, vos liens, votre niveau et votre nombre d’abonnés, la date de création de votre chaîne, ce que vous dites de votre diffusion, vos diffusions passées avec leur nombre de spectateurs, et vos messages dans les clavardages, avec une marque si vous êtes propriétaire ou modérateur de la chaîne',
            ],
            [
              'Les propriétaires des chaînes que vous suivez',
              'Le fait que vous les suivez, depuis quand, et votre niveau',
            ],
            [
              'Les propriétaires et les modérateurs d’une chaîne',
              'Qui modère cette chaîne, et qui est banni de son clavardage, pour combien de temps et pourquoi',
            ],
            [
              'Nous',
              'Tout ce qui figure sur cette page, sauf votre mot de passe. Nous le consultons lorsque c’est nécessaire pour faire fonctionner le site, traiter un signalement ou vous répondre',
            ],
          ]}
        />
      ),
    },
    {
      id: 'why',
      title: 'Pourquoi nous pouvons le faire',
      body: () => (
        <>
          <p>
            Nous n’utilisons les renseignements que pour ce que cette page indique. Lorsque la loi
            exige votre consentement, comme le font les lois du Canada et de ses provinces sur la
            protection des renseignements personnels, vous le donnez en créant un compte, en
            remplissant votre profil, en clavardant ou en diffusant après avoir pu lire cette page.
            Vous pouvez le retirer à tout moment&nbsp;: supprimez ce que vous avez entré, ou votre
            compte. Sans les renseignements nécessaires à un compte, nous ne pouvons pas vous en
            offrir un.
          </p>
          <p>
            Là où s’applique le droit de la protection des données de l’Union européenne, du
            Royaume-Uni ou un droit semblable, nous nous appuyons sur&nbsp;:
          </p>
          <ul>
            <li>
              <strong>notre entente avec vous</strong>, pour votre compte, votre chaîne, le
              clavardage, les chaînes suivies et les niveaux;
            </li>
            <li>
              <strong>notre intérêt légitime</strong> à avoir un site qui fonctionne et qui est sûr,
              pour les limites, les sessions, le nombre de spectateurs, les journaux, les
              bannissements, les signalements et les sauvegardes;
            </li>
            <li>
              <strong>la loi</strong>, lorsqu’une autorité ou un tribunal peut exiger de nous des
              renseignements.
            </li>
          </ul>
          <p>
            Vous n’êtes pas obligé de nous donner des renseignements pour regarder. Sans nom
            d’utilisateur, adresse courriel et mot de passe, vous ne pouvez pas avoir de compte.
            Aucun programme ne prend à votre sujet de décision ayant des effets juridiques.
          </p>
        </>
      ),
    },
    {
      id: 'others',
      title: 'Qui d’autre traite des renseignements',
      body: () => (
        <>
          <p>
            Les entreprises suivantes peuvent traiter des renseignements pour nous, si nous faisons
            appel à elles pour ce site&nbsp;:
          </p>
          <ul>
            <li>
              l’entreprise qui exploite l’ordinateur où le site est hébergé, et un réseau placé
              devant lui;
            </li>
            <li>
              l’entreprise qui achemine nos courriels, qui reçoit votre adresse et le texte du
              courriel et peut les conserver un certain temps;
            </li>
            <li>
              l’entreprise qui stocke nos copies de sauvegarde, si nous en gardons ailleurs que sur
              le serveur. Elles sont chiffrées avant d’y arriver;
            </li>
            <li>
              un service de stockage à partir duquel votre navigateur charge la vidéo. Il voit alors
              votre adresse IP.
            </li>
          </ul>
          <p>
            Si vous activez les notifications du navigateur pour la chaîne du site, elles sont
            acheminées par l’entreprise qui a créé votre navigateur. Si vous vous connectez à son
            clavardage avec un compte du Fédivers ou avec votre propre site Web, le serveur
            communique avec ce service pour le vérifier. Si vous suivez cette chaîne à partir du
            Fédivers, elle affiche votre nom et votre image de là-bas jusqu’à ce que vous cessiez de
            la suivre.
          </p>
          <p>
            Certaines de ces entreprises peuvent se trouver dans une autre province ou un autre pays
            que vous, par exemple à l’extérieur du Québec ou du Canada. Le droit de cet endroit
            s’applique alors aussi aux renseignements, et les tribunaux et les autorités de cet
            endroit peuvent les demander. Lorsque la loi exige des mesures de protection à cet
            égard, nous en convenons avec ces entreprises. Écrivez-nous si vous voulez savoir à
            quelles entreprises nous faisons appel et où elles se trouvent.
          </p>
          <p>
            Nous ne transmettons des renseignements aux autorités que si la loi l’exige ou pour
            protéger quelqu’un d’un préjudice grave. Si nous apprenons que le site a servi à
            l’exploitation ou à l’abus sexuels d’enfants, nous prévenons le service de signalement
            ou la police que la loi désigne. Dans ce cas, il se peut que nous n’ayons pas le droit
            de vous le dire.
          </p>
          <p>
            Si quelqu’un nous envoie un avis selon lequel une diffusion viole son droit d’auteur,
            nous le transmettons au propriétaire de la chaîne. Nous ne disons pas à l’expéditeur qui
            est cette personne, à moins qu’un tribunal l’ordonne ou que la loi l’exige.
          </p>
        </>
      ),
    },
    {
      id: 'retention',
      title: 'Combien de temps nous les conservons',
      body: () => (
        <>
          <LegalTable
            head={['Renseignements', 'Combien de temps']}
            rows={[
              [
                'Compte, profil, chaîne, chaînes suivies, niveau, historique des diffusions',
                'Jusqu’à ce que vous supprimiez le compte',
              ],
              [
                'Un navigateur connecté',
                'Jusqu’à ce que vous vous déconnectiez, ou 30 jours après la dernière visite',
              ],
              [
                'Les codes que nous envoyons par courriel',
                'Jusqu’à ce qu’ils soient utilisés, ou environ un jour après leur expiration',
              ],
              ['Les messages du clavardage', 'Environ 2 heures'],
              [
                'Les noms dans le clavardage de la chaîne du site, sans compte',
                'Jusqu’à ce que nous les supprimions',
              ],
              [
                'Les signalements',
                'Jusqu’à la suppression du compte de l’auteur du signalement ou de celui de la chaîne',
              ],
              [
                'Les bannissements d’un clavardage',
                'Jusqu’à ce qu’ils soient levés ou que l’un des comptes soit supprimé. Ceux qui ont expiré sont supprimés la prochaine fois que la chaîne bannit quelqu’un',
              ],
              [
                'Une adresse bloquée, un navigateur qui reçoit des notifications et les abonnés du Fédivers, le tout pour la chaîne du site',
                'Jusqu’à ce que nous levions le blocage, que vous désactiviez les notifications ou que l’abonné cesse de suivre la chaîne',
              ],
              [
                'Le journal',
                'Le fichier est supprimé après 2 semaines au plus tard. Les 500 lignes les plus récentes restent en mémoire jusqu’à ce que de nouvelles les remplacent ou que le serveur redémarre. Le journal du programme qui convertit la vidéo, et une copie du journal que le système du serveur peut faire, peuvent remonter plus loin. Demandez-nous jusqu’où',
              ],
              [
                'Les copies de sauvegarde de la base de données',
                'Environ un jour sur le serveur. Une copie faite avant une mise à jour reste jusqu’à ce que nous sachions que la mise à jour fonctionne, habituellement quelques jours. Les copies chiffrées gardées ailleurs, si nous en gardons, jusqu’à 30 jours environ. Toutes peuvent contenir des renseignements supprimés entre-temps',
              ],
              [
                'Ce que la loi nous oblige à conserver\u00a0: à qui appartenait la chaîne visée par un avis de droit d’auteur, les preuves que nous avons signalées à la police et les registres des incidents de sécurité',
                'Aussi longtemps que la loi le prévoit, par exemple 6 ou 12 mois pour un avis de droit d’auteur au Canada, même si vous supprimez votre compte entre-temps',
              ],
            ]}
          />
          <p>
            Lorsque vous supprimez votre compte, ce qui s’y rattache est supprimé immédiatement. Les
            messages que vous avez écrits sur d’autres chaînes perdent votre nom et sont supprimés
            avec les autres messages, après environ deux heures. Il reste une entrée indiquant qu’un
            compte a existé&nbsp;: un numéro inventé, le moment de sa création et de sa suppression,
            et une couleur. Elle ne contient ni nom ni adresse.
          </p>
        </>
      ),
    },
    {
      id: 'rights',
      title: 'Vos droits',
      body: ({ contact }) => (
        <>
          <p>
            Vous pouvez voir et modifier la plupart de vos renseignements dans vos paramètres, et y
            supprimer votre compte. Selon l’endroit où vous vivez, vous avez aussi le droit&nbsp;:
          </p>
          <ul>
            <li>
              de savoir ce que nous avons à votre sujet, d’où cela provient et à qui nous l’avons
              transmis;
            </li>
            <li>
              d’obtenir une copie de vos renseignements, y compris sous une forme que d’autres
              programmes peuvent lire;
            </li>
            <li>de faire rectifier des renseignements erronés ou d’en faire supprimer;</li>
            <li>de retirer votre consentement;</li>
            <li>
              de nous faire cesser de montrer quelque chose à votre sujet, ou d’empêcher que des
              moteurs de recherche le trouvent, si cela vous cause un préjudice grave ou enfreint la
              loi;
            </li>
            <li>
              de vous opposer à une utilisation que nous fondons sur notre intérêt légitime, ou de
              la faire limiter;
            </li>
            <li>
              de porter plainte auprès de l’autorité de l’endroit où vous vivez. Au Canada, c’est le{' '}
              <a href="https://www.priv.gc.ca/fr/">
                Commissariat à la protection de la vie privée du Canada
              </a>
              , au Québec, la{' '}
              <a href="https://www.cai.gouv.qc.ca">Commission d’accès à l’information</a>, et
              l’Alberta et la Colombie-Britannique ont leur propre commissariat.
            </li>
          </ul>
          <p>
            Si vous ne pouvez pas vous connecter, par exemple parce que votre compte est suspendu ou
            que vous n’avez plus accès à votre courriel, nous pouvons supprimer le compte pour vous.
          </p>
          <p>
            Pour cela, écrivez à {contact}. Il se peut que nous devions vous demander une preuve que
            le compte est à vous, habituellement un courriel envoyé de son adresse. Nous répondons
            dans les 30 jours, sans frais. S’il nous faut plus de temps ou si nous devons refuser,
            nous vous disons pourquoi dans ce délai et ce que vous pouvez faire.
          </p>
        </>
      ),
    },
    {
      id: 'children',
      title: 'Enfants',
      body: ({ contact }) => (
        <>
          <p>
            Le site ne s’adresse pas aux enfants de moins de 14 ans, et à certains endroits l’âge
            est plus élevé. Si vous croyez qu’un enfant plus jeune a un compte, écrivez à {contact}.
            Nous supprimons alors le compte.
          </p>
          <p>
            Les chaînes, les profils et les clavardages sont publics pour tout le monde, quel que
            soit l’âge, et les moteurs de recherche peuvent trouver les chaînes. Si vous avez moins
            de 18 ans, n’utilisez pas votre vrai nom, et ne montrez ni n’écrivez où vous habitez ou
            quelle école vous fréquentez. Vos parents peuvent nous écrire au sujet de votre compte.
          </p>
        </>
      ),
    },
    {
      id: 'security',
      title: 'Comment nous protégeons les renseignements',
      body: () => (
        <p>
          Les mots de passe, les connexions et les codes ne sont conservés que sous forme
          d’empreintes. Votre clé de diffusion est conservée d’une façon qui nous permet de vous la
          montrer; remplacez-la donc si quelqu’un l’a vue. Il en va de même de la clé qui relie un
          navigateur au clavardage, laquelle prend fin lorsque vous vous déconnectez. Le nombre de
          mots de passe erronés est limité. Aucun système n’est parfaitement sûr&nbsp;: s’il arrive
          à vos renseignements quelque chose qui présente pour vous un risque de préjudice sérieux,
          nous vous en informons, ainsi que l’autorité, comme la loi l’exige et dès que possible.
        </p>
      ),
    },
    {
      id: 'cookies',
      title: 'Témoins (cookies)',
      body: () => (
        <p>
          Le site ne stocke sur votre appareil que ce dont il a besoin pour fonctionner. La page sur
          les <Link href="/legal/cookies">témoins (cookies)</Link> en donne la liste complète.
        </p>
      ),
    },
    {
      id: 'responsible',
      title: 'Qui est responsable',
      body: ({ operator, address, contact }) => (
        <p>
          Le responsable est {operator}
          {address && `, ${address}`}. La personne responsable de la protection des renseignements
          personnels est celle qui le dirige&nbsp;: le propriétaire ou, dans une entreprise, sa plus
          haute autorité. Écrivez à {contact} pour toute question, demande ou plainte au sujet de
          vos renseignements.
        </p>
      ),
    },
    {
      id: 'changes',
      title: 'Modifications',
      body: () => (
        <p>
          Nous modifions cette page lorsque le site traite les renseignements d’une autre façon. La
          date en haut de la page indique depuis quand elle s’applique. Si nous voulons utiliser
          pour quelque chose de nouveau des renseignements que nous avons déjà, nous vous demandons
          d’abord votre accord lorsque la loi l’exige.
        </p>
      ),
    },
  ],
};
