import Link from 'next/link';
import { LegalTable } from '../LegalTable';
import { LegalDocument } from '../types';

export const privacy: LegalDocument = {
  slug: 'privacy',
  effective: '2026-12-29',
  description:
    'Quels renseignements ce site conserve à votre sujet, pourquoi, combien de temps et qui peut les voir.',
  intro: ({ site, operator }) => (
    <>
      <p>
        Cette page indique quels renseignements personnels {site} traite. Le responsable est{' '}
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
              sont eux aussi qu’en mémoire. Ils servent pendant un jour au maximum et sont oubliés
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
              <strong>Réseaux et services de courriel bloqués.</strong> Nous pouvons tenir une
              liste, avec une note, de réseaux et de domaines de courriel qui ont servi à enfreindre
              les règles. Le serveur y compare votre adresse IP et le domaine de votre adresse
              courriel lorsque vous vous inscrivez, changez d’adresse courriel ou commencez une
              diffusion. Vous pouvez quand même regarder à partir de là.
            </li>
            <li>
              <strong>Trouver les problèmes.</strong> Le lecteur de la chaîne du site indique au
              serveur la qualité de lecture de la vidéo&nbsp;: vitesse, retard et erreurs. Le
              serveur s’en sert pour nous montrer des moyennes.
            </li>
            <li>
              <strong>Journal.</strong> Le serveur tient un journal des erreurs, des diffusions qui
              commencent et se terminent, et des mots de passe erronés pour l’administration ou pour
              une diffusion privée. Il contient l’adresse d’où provenait une diffusion à côté du nom
              de la chaîne, et l’adresse d’où provenait un mot de passe erroné. Il peut contenir
              celle d’un visiteur lorsque le réseau placé devant le serveur n’est pas bien
              configuré. Pendant que nous cherchons la cause d’un problème, nous pouvons y faire
              noter chaque requête.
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
              votre nom d’utilisateur, la date de votre inscription, votre adresse courriel et le
              fait que vous l’avez confirmée ou non, ou jusqu’à quand vous devez le faire. Si vous
              la changez, aussi la nouvelle adresse jusqu’à ce que vous la confirmiez;
            </li>
            <li>
              une empreinte à sens unique de votre mot de passe. Nous ne pouvons pas lire le mot de
              passe lui-même, et personne ne peut le retrouver à partir de là avec un effort
              raisonnable s’il est bon;
            </li>
            <li>
              votre photo de profil, votre bannière, votre description et vos liens, si vous en
              ajoutez. Les images sont enregistrées de nouveau sans données cachées, comme l’endroit
              où une photo a été prise;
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
              qui vous ont déjà donné des points parce que vous les suivez. Ce qui remonte à plus
              d’une semaine est supprimé lorsque vous récupérez votre prochaine récompense
              quotidienne;
            </li>
            <li>
              les signalements que vous envoyez, avec votre nom et l’indication que votre adresse
              courriel était alors confirmée ou non, et ceux qui visent votre chaîne ou des messages
              que vous avez écrits;
            </li>
            <li>
              quels courriels envoyés à tout le monde vous étaient destinés, s’ils ont été envoyés
              et quand, et ce que le serveur de courriel a répondu;
            </li>
            <li>quand et pourquoi nous avons suspendu votre compte, le cas échéant.</li>
          </ul>
          <p>
            Nous ne vous envoyons des courriels qu’au sujet de votre compte et du site&nbsp;: des
            codes pour confirmer votre adresse ou pour choisir un nouveau mot de passe, un message
            lorsque votre mot de passe a été changé, un message à votre ancienne adresse lorsque
            quelqu’un la change et, de temps à autre, quelque chose que tout le monde doit savoir,
            comme une modification des conditions ou un incident touchant des renseignements. Nous
            n’envoyons pas de publicité. Les codes et les messages au sujet de votre compte sont en
            français si c’est la langue de votre compte, et en anglais si c’en est une autre. Si
            nous ne connaissons pas la langue, ils sont dans les deux.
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
          après environ deux heures. Pour repérer les messages indésirables, le serveur compare les
          nouveaux messages à ceux de la dernière minute. Lorsque quelqu’un signale un message, nous
          en gardons une copie avec le signalement&nbsp;: le texte, son auteur, l’heure et la
          chaîne. Si vous clavardez sans compte sur la chaîne du site, le serveur conserve les noms
          et la couleur que vous y recevez ou choisissez, le moment de votre première visite et, à
          environ un jour près, celui de la dernière.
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
            la résolution, le débit et le nom du logiciel. Le site les utilise pendant que vous êtes
            en direct. Le journal du programme qui convertit la vidéo peut les contenir plus
            longtemps.
          </p>
          <p>
            Nous conservons votre choix de laisser ou non les moteurs de recherche afficher votre
            chaîne. Vous le faites dans votre tableau de bord. Si vous ne le permettez pas, nous le
            leur indiquons, y compris pour l’image en direct, et nous ne mettons pas la chaîne dans
            la liste de pages que nous leur fournissons. Nous leur demandons de ne jamais
            répertorier séparément les photos de profil et les bannières. La plupart respectent ces
            demandes, mais il peut falloir des semaines pour que l’un d’eux oublie une chaîne qu’il
            connaissait. Sur ce site, tout le monde peut trouver la chaîne dans tous les cas, et un
            lien vers elle que quelqu’un partage ailleurs affiche quand même un aperçu avec votre
            nom, votre photo de profil et votre description.
          </p>
          <p>
            Nous conservons aussi les adresses IP d’où provenaient vos diffusions. Elles ne servent
            qu’aux dossiers décrits dans la section suivante.
          </p>
        </>
      ),
    },
    {
      id: 'records',
      title: 'Lorsque nous suspendons un compte ou avons besoin de preuves',
      body: ({ privacyContact }) => (
        <>
          <p>
            Nous conservons un dossier sur un compte lorsque nous le suspendons, lorsqu’il est
            supprimé alors qu’il est suspendu ou qu’il est visé par des signalements en attente ou
            par un avis de prétendue violation du droit d’auteur que nous n’avons pas encore traité,
            et lorsque nous croyons qu’il peut servir de preuve, par exemple après un tel avis. Le
            dossier indique ce qui était connu à ce moment-là&nbsp;:
          </p>
          <ul>
            <li>
              le nom d’utilisateur, l’adresse courriel, le jour de l’inscription, la langue, la
              description et les liens;
            </li>
            <li>les navigateurs connectés, avec leurs adresses IP et les heures;</li>
            <li>
              la chaîne et ses diffusions, avec leurs heures et les adresses IP d’où elles
              provenaient;
            </li>
            <li>
              les signalements visant la chaîne et ceux visant des messages que la personne a écrits
              dans n’importe quel clavardage, avec le texte du message et le nom de l’auteur du
              signalement;
            </li>
            <li>
              les messages de clavardage qui existaient encore&nbsp;: ceux de la chaîne, y compris
              ceux d’autres personnes, et ceux que la personne a écrits sur d’autres chaînes, avec
              les noms d’utilisateur. Un dossier qui porte sur le droit d’auteur ne les contient
              pas, ni les signalements visant des messages.
            </li>
          </ul>
          <p>
            Il ne contient ni vidéo, ni image, ni mot de passe. Nous sommes les seuls à pouvoir le
            voir, et nous ne le transmettons qu’à quelqu’un qui y a droit, comme la police munie
            d’une ordonnance d’un tribunal. Nous le conservons pendant 30 jours, ou pendant 6 mois
            lorsqu’il porte sur le droit d’auteur, et plus longtemps seulement si la loi ou une
            réclamation l’exige, chaque fois pour au plus 2 ans à compter du jour où nous
            prolongeons ce délai. Les 6 mois courent à compter du jour où nous avons reçu un avis de
            prétendue violation du droit d’auteur ou, si nous créons le dossier nous-mêmes à la
            main, du jour où nous le créons. Il est ensuite supprimé automatiquement. Il demeure
            lorsque le compte est supprimé. Le site ne vous avertit pas lorsqu’il en existe un.
            Écrivez à {privacyContact} pour le demander, et nous vous le disons, à moins que la loi
            l’interdise.
          </p>
          <p>
            Nous tenons aussi une liste de ce que nous avons fait au sujet des comptes, des
            signalements, des avis de prétendue violation du droit d’auteur et des paramètres. Elle
            contient l’heure, le nom d’utilisateur, notre raison ou notre note, et notre propre
            adresse IP.
          </p>
        </>
      ),
    },
    {
      id: 'notices',
      title: 'Lorsqu’il y a un avis de prétendue violation du droit d’auteur',
      body: () => (
        <>
          <p>
            Si vous nous envoyez un{' '}
            <Link href="/legal/copyright">avis de prétendue violation du droit d’auteur</Link>, avec
            le formulaire ou par courriel, nous conservons ce qu’il contient. C’est ce que la loi
            canadienne demande&nbsp;: votre nom, votre adresse, votre adresse courriel, l’œuvre,
            votre droit sur elle, la chaîne, ainsi que ce qui s’y est passé et quand. Nous
            conservons aussi la date de réception de l’avis, ce qu’il en est advenu et le moment où
            nous vous en avons informé. Le formulaire n’utilise votre adresse IP que pour les
            limites et ne la conserve pas avec l’avis.
          </p>
          <p>
            La loi nous oblige à transmettre l’avis en entier au propriétaire de la chaîne. Nous le
            faisons par courriel, et le propriétaire apprend donc votre nom et la façon de vous
            joindre. Nous ne vous disons pas qui est le propriétaire.
          </p>
          <p>
            Si l’avis vise votre chaîne, nous le conservons avec votre compte et nous créons un
            dossier sur le compte lorsque nous vous l’envoyons, ou lorsque le compte est supprimé
            avant. Dans ce dernier cas, nous envoyons l’avis à l’adresse courriel qui figure dans le
            dossier. Le dossier ne contient pas de messages de clavardage. Il est supprimé 6 mois
            après la réception de l’avis, ou un an après ce jour s’il y a une procédure judiciaire.
            Si l’avis se révèle être un message indésirable, son texte et un dossier qui n’existe
            qu’à cause de lui sont supprimés immédiatement, et ce qui en reste, avec le nom et
            l’adresse courriel de l’expéditeur, après 30 jours.
          </p>
          <p>
            Nous conservons un avis pendant 6 mois à compter du jour de sa réception, ou pendant un
            an si l’expéditeur s’adresse au tribunal et nous en informe, et au moins jusqu’à 30
            jours après l’avoir traité. Il est ensuite supprimé automatiquement.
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
              'Tout le monde, et les moteurs de recherche si vous leur permettez d’afficher votre chaîne',
              'Votre nom d’utilisateur, votre photo de profil, votre bannière, votre description, vos liens, votre niveau et votre nombre d’abonnés, la date de création de votre chaîne, ce que vous dites de votre diffusion, vos diffusions passées avec leur nombre de spectateurs, et vos messages dans les clavardages, avec une mention si vous êtes propriétaire ou modérateur de la chaîne',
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
              'Le propriétaire d’une chaîne visée par votre avis de prétendue violation du droit d’auteur',
              'L’avis en entier, avec votre nom, votre adresse et votre adresse courriel',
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
            remplissant votre profil, en clavardant, en diffusant ou en envoyant un avis de
            prétendue violation du droit d’auteur après avoir pu lire cette page. Vous pouvez le
            retirer à tout moment&nbsp;: supprimez ce que vous avez entré, ou votre compte. Sans les
            renseignements nécessaires à un compte, nous ne pouvons pas vous en offrir un. Les
            dossiers, les signalements et les journaux servent à examiner des violations et à
            traiter des réclamations. Dans la mesure permise par la loi, ils sont conservés pendant
            la durée prévue même si vous retirez votre consentement.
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
              bannissements, les blocages, les signalements, les avis de prétendue violation du
              droit d’auteur, les dossiers et les sauvegardes;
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
      body: ({ privacyContact }) => (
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
              l’entreprise qui achemine nos courriels&nbsp;: elle reçoit votre adresse et le texte
              du courriel, et peut les conserver un certain temps;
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
            Fédivers, elle affiche le nom et l’image que vous y utilisez jusqu’à ce que vous cessiez
            de la suivre.
          </p>
          <p>
            Certaines de ces entreprises peuvent se trouver dans une autre province ou un autre pays
            que vous, par exemple à l’extérieur du Québec ou du Canada. Le droit de cet endroit
            s’applique alors aussi aux renseignements, et les tribunaux et les autorités de cet
            endroit peuvent les demander. Lorsque la loi exige des mesures de protection à cet
            égard, nous en convenons avec ces entreprises. Écrivez à {privacyContact} si vous voulez
            savoir à quelles entreprises nous faisons appel et où elles se trouvent.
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
                'Un compte dont l’adresse courriel n’a jamais été confirmée, si vous vous êtes inscrit alors que le site pouvait envoyer des courriels',
                'Jusqu’à 30 jours après que notre serveur de courriel a accepté le premier courriel contenant un code pour cette adresse, et environ 2 jours de plus au maximum. Si un code ultérieur ne peut pas être envoyé, les 30 jours recommencent avec le prochain qui peut l’être. Ils recommencent aussi si vous changez l’adresse, mais tout cela prend fin après 90 jours pendant lesquels vous aviez un code. Le compte demeure si aucun code n’a pu être envoyé, si vous avez déjà diffusé, s’il est suspendu, si vous modérez une chaîne, ou s’il existe un dossier à son sujet, un signalement envoyé par vous ou visant votre chaîne ou un de vos messages, ou un avis de prétendue violation du droit d’auteur visant votre chaîne',
              ],
              [
                'Un navigateur connecté',
                'Jusqu’à ce que vous vous déconnectiez, ou 30 jours après la dernière visite',
              ],
              [
                'Les codes que nous envoyons par courriel',
                'Jusqu’à ce qu’ils soient utilisés, ou environ un jour après leur expiration',
              ],
              [
                'Les messages du clavardage',
                'Environ 2 heures. Un signalement et un dossier peuvent en garder une copie plus longtemps',
              ],
              [
                'Les noms dans le clavardage de la chaîne du site, sans compte',
                'Jusqu’à 90 jours après votre dernière visite, et environ 2 jours de plus au maximum. Si vous vous y êtes authentifié, ou si nous vous avons nommé modérateur ou bloqué, jusqu’à ce que nous les supprimions',
              ],
              [
                'Les adresses IP d’où provenaient vos diffusions',
                'Jusqu’à 90 jours après la fin de la diffusion, ou jusqu’à ce que vous supprimiez le compte',
              ],
              [
                'Un signalement en attente, avec une copie du message s’il en vise un',
                'Jusqu’à ce que nous l’ayons traité ou que le compte signalé soit supprimé. S’il vise un message, il s’agit du compte de son auteur\u00a0: le signalement demeure donc lorsque la chaîne est supprimée, sans le nom de celle-ci. Si ce compte a été supprimé avant le signalement, celui-ci demeure sans nom jusqu’à ce que nous l’ayons traité. Si vous l’avez envoyé et supprimez votre compte, il demeure sans votre nom, mais avec ce que vous avez écrit et l’indication que votre adresse courriel était confirmée ou non',
              ],
              [
                'Un signalement que nous avons traité, avec notre note et la diffusion qui était en cours',
                '1 an, ou jusqu’à la suppression de votre compte ou de celui qui est visé',
              ],
              [
                'Un dossier sur un compte',
                '30 jours, ou 6 mois lorsqu’il porte sur le droit d’auteur, à compter du jour de la réception de l’avis ou, si nous créons le dossier à la main, du jour où nous le créons. Plus longtemps seulement si la loi ou une réclamation l’exige. Même si le compte est supprimé. Le nom de l’auteur d’un signalement y reste aussi longtemps, même si son compte est supprimé',
              ],
              [
                'Un avis de prétendue violation du droit d’auteur, avec le nom et l’adresse de son expéditeur et ce qu’il en est advenu',
                '6 mois à compter du jour de sa réception, ou 1 an s’il y a une procédure judiciaire, et au moins jusqu’à 30 jours après que nous l’avons traité. Pour un message indésirable, le texte est supprimé immédiatement et le reste après 30 jours. Même si le compte est supprimé',
              ],
              [
                'Ce que nous avons fait au sujet des comptes, des signalements, des avis de prétendue violation du droit d’auteur et des paramètres',
                '1 an, même si le compte est supprimé',
              ],
              [
                'Les réseaux et les domaines de courriel bloqués, avec notre note',
                'Jusqu’à ce que nous les retirions',
              ],
              [
                'Quels courriels envoyés à tout le monde vous étaient destinés, et ce qu’ils sont devenus',
                'Jusqu’à 90 jours après la fin de l’envoi, ou jusqu’à ce que vous supprimiez le compte',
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
                'Ce que nous n’avons pas pu livrer au serveur d’un tel abonné',
                'Jusqu’à environ 30 jours après l’abandon de nos tentatives',
              ],
              [
                'Le journal',
                'Le fichier d’un jour est supprimé après environ une semaine. Les 500 lignes les plus récentes restent en mémoire jusqu’à ce que de nouvelles les remplacent ou que le serveur redémarre. Le journal du programme qui convertit la vidéo, et une copie du journal que le système du serveur peut faire, peuvent remonter plus loin. Demandez-nous jusqu’où',
              ],
              [
                'Les copies de sauvegarde de la base de données',
                'Environ un jour sur le serveur. Une copie faite avant une mise à jour reste jusqu’à ce que nous sachions que la mise à jour fonctionne, habituellement quelques jours. Les copies chiffrées gardées ailleurs, si nous en gardons, jusqu’à 30 jours environ. Toutes peuvent contenir des renseignements supprimés entre-temps',
              ],
              [
                'Ce que la loi nous oblige aussi à conserver\u00a0: ce que nous avons signalé à la police et nos notes sur les incidents de sécurité',
                'Aussi longtemps que la loi le prévoit. Nous le conservons dans un dossier ou dans nos propres notes, même si vous supprimez votre compte entre-temps',
              ],
            ]}
          />
          <p>
            Pour les comptes jamais confirmés et les noms sans compte, seul le temps pendant lequel
            le serveur est en marche est pris en compte.
          </p>
          <p>
            Lorsque vous supprimez votre compte, ce qui s’y rattache est supprimé immédiatement,
            sauf ce qui est conservé plus longtemps selon ce tableau&nbsp;: les dossiers, les avis
            de prétendue violation du droit d’auteur, un signalement en attente sans votre nom, ce
            que nous avons fait au sujet du compte, les journaux et les sauvegardes. Les messages
            que vous avez écrits sur d’autres chaînes perdent votre nom et sont supprimés avec les
            autres messages, après environ deux heures. Si quelqu’un signale l’un d’eux pendant ce
            temps, le signalement en garde une copie sans votre nom. Pendant 2 jours au maximum, il
            reste une entrée indiquant qu’un compte a existé&nbsp;: un numéro aléatoire, le moment
            de sa création et de sa suppression, et une couleur. Elle ne contient ni nom ni adresse.
          </p>
          <p>
            Pendant qu’un compte est suspendu, ses images ne sont pas affichées. Un navigateur ou un
            réseau placé devant notre serveur peut encore en avoir une pendant une heure au plus.
          </p>
        </>
      ),
    },
    {
      id: 'rights',
      title: 'Vos droits',
      body: ({ privacyContact }) => (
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
              programmes peuvent lire. Pour cela, il y a «&nbsp;Télécharger vos données&nbsp;» sous
              Sécurité, dans vos paramètres;
            </li>
            <li>de faire rectifier des renseignements erronés ou d’en faire supprimer;</li>
            <li>de retirer votre consentement;</li>
            <li>
              d’exiger que nous cessions de montrer un renseignement à votre sujet, ou que nous
              empêchions les moteurs de recherche de le trouver, si cela vous cause un préjudice
              grave ou enfreint la loi. Dans votre tableau de bord, vous pouvez vous-même empêcher
              les moteurs de recherche d’afficher votre chaîne;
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
              l’Alberta et la Colombie-Britannique ont leur propre commissaire.
            </li>
          </ul>
          <p>
            Le téléchargement est un fichier JSON, que vous pouvez obtenir jusqu’à 3 fois par heure.
            Il ne contient pas ce qui permettrait à d’autres d’entrer dans votre compte&nbsp;: les
            mots de passe, les jetons et votre clé de diffusion. Il n’indique pas non plus qui a
            décidé d’un bannissement, et ne contient ni les signalements visant votre chaîne ou vos
            messages, ni les avis de prétendue violation du droit d’auteur visant votre chaîne, ni
            les dossiers, ni notre liste de ce que nous avons fait. Si vous avez signalé un message,
            le fichier contient ce message, sauf s’il était déjà masqué au moment de votre
            signalement. Écrivez-nous au sujet de ce qui manque. Nous ne pouvons pas toujours tout
            vous donner, par exemple lorsque cela révélerait des renseignements sur quelqu’un
            d’autre.
          </p>
          <p>
            Si vous ne pouvez pas vous connecter, par exemple parce que votre compte est suspendu ou
            que vous n’avez plus accès à votre courriel, nous pouvons vous donner une copie ou
            supprimer le compte pour vous.
          </p>
          <p>
            Pour cela, écrivez à {privacyContact}. Il se peut que nous devions vous demander une
            preuve que le compte est à vous, habituellement un courriel envoyé de son adresse. Nous
            répondons dans les 30 jours, sans frais. S’il nous faut plus de temps ou si nous devons
            refuser, nous vous disons pourquoi dans ce délai et ce que vous pouvez faire.
          </p>
        </>
      ),
    },
    {
      id: 'children',
      title: 'Enfants',
      body: ({ privacyContact }) => (
        <>
          <p>
            Le site ne s’adresse pas aux enfants de moins de 14 ans, et à certains endroits l’âge
            est plus élevé. Si vous croyez qu’un enfant plus jeune a un compte, écrivez à{' '}
            {privacyContact}. Nous supprimons alors le compte.
          </p>
          <p>
            Les chaînes, les profils et les clavardages sont publics pour tout le monde, quel que
            soit l’âge. Il n’y a aucun moyen de rendre les vôtres privés, et nous ne savons pas qui
            a moins de 18 ans. C’est pourquoi nous demandons aux moteurs de recherche de ne pas
            afficher une nouvelle chaîne tant que son propriétaire ne l’a pas permis dans le tableau
            de bord. Les chaînes créées avant l’arrivée de cette option sont affichées jusqu’à ce
            que leur propriétaire la désactive. Si vous avez moins de 18 ans, laissez-la désactivée,
            n’utilisez pas votre vrai nom, et ne montrez ni n’écrivez où vous habitez ou quelle
            école vous fréquentez. Vos parents peuvent nous écrire au sujet de votre compte.
          </p>
        </>
      ),
    },
    {
      id: 'security',
      title: 'Comment nous protégeons les renseignements',
      body: () => (
        <p>
          Les mots de passe, les jetons de connexion et les codes ne sont conservés que sous forme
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
      body: ({ operator, address, privacyPerson, privacyContact }) => (
        <p>
          Le responsable est {operator}
          {address && `, ${address}`}.{' '}
          {privacyPerson
            ? `Responsable de la protection des renseignements personnels\u00a0: ${privacyPerson}.`
            : 'La personne responsable de la protection des renseignements personnels est celle qui a la plus haute autorité\u00a0: le propriétaire ou, dans une entreprise, la personne qui la dirige.'}{' '}
          Écrivez à {privacyContact} pour toute question, demande ou plainte au sujet de vos
          renseignements.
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
