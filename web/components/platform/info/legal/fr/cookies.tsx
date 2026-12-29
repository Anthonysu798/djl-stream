import Link from 'next/link';
import { LegalTable } from '../LegalTable';
import { LegalDocument } from '../types';

export const cookies: LegalDocument = {
  slug: 'cookies',
  effective: '2026-12-28',
  description: 'Tout ce que ce site stocke dans votre navigateur, et à quoi cela sert.',
  intro: ({ site }) => (
    <p>
      {site} n’utilise aucun témoin (cookie) à des fins de publicité ou de statistiques, et aucune
      autre entreprise n’en dépose ici. Cette page énumère ce que le site stocke dans votre
      navigateur. Cela sert à faire fonctionner le site comme vous l’avez demandé et jamais à vous
      suivre; c’est pourquoi le site ne demande pas de consentement.
    </p>
  ),
  sections: [
    {
      id: 'cookies',
      title: 'Témoins (cookies)',
      body: () => (
        <>
          <p>
            Le serveur dépose les témoins ci-dessous. Les scripts de votre navigateur ne peuvent pas
            les lire. En https, les noms des deux premiers et du dernier commencent par{' '}
            <code>__Host-</code>, ce qui empêche d’autres adresses de les déposer.
          </p>
          <LegalTable
            head={['Nom', 'À quoi il sert', 'Durée de conservation']}
            rows={[
              [
                <code>djl_stream_account</code>,
                'Vous permet de rester connecté à votre compte',
                '30 jours après votre dernière visite, ou jusqu’à ce que vous vous déconnectiez',
              ],
              [
                <code>djl_stream_device</code>,
                'Retient que vous vous êtes déjà connecté à votre compte dans ce navigateur, afin que des inconnus qui tentent de deviner votre mot de passe ne puissent pas vous empêcher d’entrer. Il contient le numéro de votre compte et ne connecte personne',
                '1 an après votre dernière connexion. Il n’a plus d’effet une fois votre mot de passe changé',
              ],
              [
                <code>djl_stream_chat_token</code>,
                'Retient qui vous êtes dans le clavardage de la chaîne du site',
                '1 an',
              ],
              [
                <>
                  <code>djl_stream_viewer</code>, <code>djl_stream_viewer_embed</code>
                </>,
                'Retient que vous avez entré le mot de passe, pendant que la chaîne du site est privée',
                '30 jours',
              ],
              [
                <code>djl_stream_session</code>,
                'Retient que vous vous êtes connecté à la chaîne du site, si l’exploitant a installé un module d’extension qui l’exige',
                'Un jour dans la plupart des cas, 30 jours au maximum',
              ],
              [
                <code>djl_stream_admin_session</code>,
                'Permet à l’exploitant de rester connecté à l’administration. Les visiteurs ne le reçoivent jamais',
                '8 heures après la dernière utilisation, 7 jours au maximum',
              ],
            ]}
          />
        </>
      ),
    },
    {
      id: 'storage',
      title: 'Réglages dans votre navigateur',
      body: () => (
        <>
          <p>
            Votre navigateur retient aussi certains choix dans son stockage local. Ils restent sur
            votre appareil jusqu’à ce que vous effaciez les données du site et ne sont pas envoyés
            avec chaque requête, contrairement aux témoins.
          </p>
          <ul>
            <li>
              la langue, le mode clair ou sombre, le fait que la liste des chaînes et le clavardage
              sont ouverts ou non, le fait que vous avez désactivé les raccourcis clavier, et le
              fait que vous avez fermé le message de la page d’accueil;
            </li>
            <li>
              le volume, le fait que le lecteur reste près du direct ou non, et la largeur du
              clavardage;
            </li>
            <li>
              le fait que vous avez dit avoir 18 ans ou plus, si une diffusion vous l’a demandé;
            </li>
            <li>
              pour le clavardage de la chaîne du site&nbsp;: la clé associée au nom que vous y
              utilisez;
            </li>
            <li>
              le nombre de fois que vous avez ouvert la chaîne du site, et le fait qu’elle vous a
              proposé des notifications, afin de ne le faire qu’une seule fois;
            </li>
            <li>
              si vous avez fermé un avis du site&nbsp;: le numéro aléatoire de cet avis, pour que
              vous ne le revoyiez pas. Le serveur ne le reçoit jamais.
            </li>
          </ul>
          <p>
            Jusqu’à ce que vous fermiez l’onglet, il retient aussi à quelle hauteur vous étiez sur
            les pages visitées, la qualité de lecture de la vidéo, pour choisir une bonne distance
            par rapport au direct, et quel fichier manquait lorsqu’il a rechargé une page après une
            mise à jour du site.
          </p>
        </>
      ),
    },
    {
      id: 'worker',
      title: 'Fichiers conservés pour un démarrage plus rapide',
      body: () => (
        <p>
          Le navigateur conserve les parties du site qui sont les mêmes pour tout le monde, afin de
          l’ouvrir plus vite la fois suivante. Si vous avez activé les notifications de la chaîne du
          site, il peut aussi les afficher lorsqu’aucune page du site n’est ouverte.
        </p>
      ),
    },
    {
      id: 'control',
      title: 'Comment les supprimer',
      body: () => (
        <p>
          Vous pouvez supprimer tout cela à tout moment dans les paramètres de votre navigateur.
          Vous êtes alors déconnecté, et le site reprend ses réglages par défaut. Si votre
          navigateur bloque les témoins de ce site, vous pouvez regarder, mais pas vous connecter.
          La <Link href="/legal/privacy">politique de confidentialité</Link> indique quelles données
          se trouvent sur notre serveur.
        </p>
      ),
    },
  ],
};
