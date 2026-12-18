<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { Pool, AppClient, User, Group, LocalCode, VueEnsemble } from './data'
import { VIEWS, type View } from './router'
import { renderSVG } from 'uqr'
type Lang = 'fr' | 'en'

const messages: Record<Lang, Record<string, string>> = {
  fr: {
    nav_dashboard: 'Vue d’ensemble', nav_dashboard_sub: 'État du service local',
    nav_pools: 'Annuaires', nav_pools_sub: 'User pools',
    nav_users: 'Utilisateurs', nav_users_sub: 'Comptes et statuts',
    nav_groups: 'Groupes', nav_groups_sub: 'Rôles dans les jetons',
    nav_codes: 'Codes locaux', nav_codes_sub: 'Confirmation, reset, invitation',
    nav_testeur: 'Testeur de connexion', nav_testeur_sub: 'Login, MFA, jetons décodés',
    nav_seed: 'Données de départ', nav_seed_sub: 'État déclaré au démarrage',
    nav_reglages: 'Réglages locaux', nav_reglages_sub: 'Livraison des codes, reset',
    nav_aide: 'Aide', nav_aide_sub: 'Concepts Cognito en simple',
    nav_avance: 'Fonctions avancées', nav_avance_sub: 'Attributs, import, appareils, tags',
    title_avance: 'Fonctions avancées', desc_avance: 'Attributs personnalisés, import CSV, appareils de confiance, tags et ressources simulées de l’annuaire actif.',
    avance_custom: 'Attributs personnalisés (custom:*)', avance_custom_desc: 'Le schéma métier de votre application. Les valeurs apparaissent dans GetUser et les jetons.',
    avance_no_custom: 'Aucun attribut personnalisé dans cet annuaire.',
    avance_add_attr: 'Ajouter un attribut', avance_attr_name: 'Nom (sans custom:)', avance_attr_type: 'Type',
    avance_mutable: 'Modifiable par l’utilisateur', avance_tags: 'Tags de l’annuaire (TagResource)',
    avance_tags_desc: 'Étiquettes clé=valeur, une par ligne. ARN local :',
    avance_save_tags: 'Enregistrer les tags', avance_import: 'Import d’utilisateurs CSV',
    avance_import_desc: 'Collez un CSV (en-tête GetCSVHeader). Les comptes importés sont en FORCE_CHANGE_PASSWORD, invitation dans « Codes locaux ».',
    avance_import_run: 'Lancer l’import', avance_jobs: 'Jobs d’import récents',
    avance_devices: 'Appareils de confiance', avance_devices_desc: 'Appareils connus d’un utilisateur (remembered = MFA contourné).',
    avance_devices_load: 'Afficher les appareils', avance_no_devices: 'Aucun appareil pour cet utilisateur.',
    avance_forget: 'Oublier', avance_resources: 'Domaines, resource servers, identity providers (simulés)',
    avance_domain: 'Domaine', avance_rs: 'Resource server (identifiant, nom, scopes séparés par des virgules)',
    avance_idp: 'Identity provider (nom, type)', avance_sms_note: 'SMS MFA simulé : les codes SMS apparaissent dans « Codes locaux », aucun envoi réel.',
    avance_saved: 'Enregistré', avance_import_done: 'Import terminé : {n} importé(s)',
    nav_extensions: 'Extensions', nav_extensions_sub: 'Hosted UI, OIDC, fédération, passkeys',
    title_extensions: 'Extensions', desc_extensions: 'Pages hébergées, OAuth2/OIDC, fournisseurs simulés, webhooks triggers, identity pools et passkeys — tout en local.',
    ext_oidc: 'Hosted UI et OIDC', ext_oidc_desc: 'Discovery, authorize, token, userInfo et pages de connexion hébergées de l’annuaire actif.',
    ext_clients: 'Clients OAuth', ext_idp: 'Fournisseurs d’identité simulés', ext_webhooks: 'Webhooks triggers (LambdaConfig simulée)',
    ext_webhooks_desc: 'Une ligne trigger=URL par webhook (pre-signup, post-confirmation, pre-authentication, post-authentication, custom-message, user-migration, define-auth-challenge, create-auth-challenge, verify-auth-challenge).',
    ext_save_webhooks: 'Enregistrer les webhooks', ext_identity: 'Identity pools simulés',
    ext_identity_desc: 'GetId, GetOpenIdToken et credentials temporaires factices (jamais acceptées par AWS), rôles par groupe/claim.',
    ext_identity_name: 'Nom du nouvel identity pool', ext_allow_guest: 'Identités invitées autorisées',
    ext_passkeys: 'Passkeys et identités fédérées', ext_no_passkey: 'Aucune passkey ni identité fédérée pour le moment.',
    ext_simulated_note: 'Simulations locales : SAML sans signature XML, credentials factices, aucun appel externe.',
    title_dashboard: 'Vue d’ensemble', desc_dashboard: 'Votre Cognito local, en un coup d’œil.',
    title_pools: 'Annuaires', desc_pools: 'Chaque annuaire (user pool) est isolé, avec ses applications, ses utilisateurs et ses clés de signature.',
    title_users: 'Utilisateurs', desc_users: 'Les comptes de l’annuaire sélectionné, leur statut et leurs groupes.',
    title_groups: 'Groupes', desc_groups: 'Les groupes deviennent des rôles dans les jetons (claim cognito:groups).',
    title_codes: 'Codes locaux', desc_codes: 'En production, ces codes partiraient par email ou SMS. Ici, ils restent sur votre machine.',
    title_testeur: 'Testeur de connexion', desc_testeur: 'Essayez un vrai parcours : mot de passe, double authentification, puis les jetons décodés.',
    title_seed: 'Données de départ', desc_seed: 'L’état déclaré dans votre fichier YAML, appliqué à chaque démarrage.',
    title_reglages: 'Réglages locaux', desc_reglages: 'Uniquement des réglages de développement — rien ici n’existe dans le vrai Cognito.',
    title_aide: 'Aide', desc_aide: 'Les concepts Cognito qui reviennent le plus souvent, expliqués simplement.',
    loading: 'Chargement des données locales…',
    search_global: 'Recherche globale', search_global_ph: 'Pool, utilisateur, groupe, écran…',
    search_no_result: 'Aucun résultat pour cette recherche.', search_hint: 'Ctrl+K',
    kind_pool: 'Annuaire', kind_user: 'Utilisateur', kind_group: 'Groupe', kind_view: 'Écran',
    all_groups: 'Tous les groupes', pending_codes_user: 'Codes en attente ({n})',
    codes_filtered: 'Codes de {email}', clear_filter: 'Tout afficher',
    no_codes_user: 'Aucun code en attente pour cet utilisateur.',
    empty_pools: 'Aucun annuaire. Créez-en un pour commencer.', api_unreachable: 'API interne injoignable : le binaire Go tourne-t-il ?',
    retry: 'Réessayer', no_pool: 'Aucun annuaire pour l’instant. Créez-en un pour commencer, ou démarrez avec un seed YAML.',
    active_directory: 'Annuaire actif (user pool)', local_only: 'Développement local uniquement',
    local_only_desc: 'Ne pas exposer, ne pas utiliser en production.',
    theme: 'Thème', theme_system: 'Système', theme_light: 'Clair', theme_dark: 'Sombre', language: 'Langue',
    cancel: 'Annuler', save: 'Enregistrer', create: 'Créer', edit: 'Modifier', delete: 'Supprimer',
    close: 'Fermer', copy: 'Copier', copied: '{label} copié dans le presse-papiers', confirm: 'Confirmer',
    refresh: 'Actualiser', name: 'Nom', email: 'Email', password: 'Mot de passe', description: 'Description',
    error_generic: 'L’opération a échoué. Vérifiez les valeurs puis réessayez.', saving: 'Enregistrement…',
    need_pool: 'Créez d’abord un annuaire (onglet « Annuaires »), puis revenez ici.',
    service: 'Service', online: '● En ligne', user_pools_stat: 'Annuaires',
    users_active: 'Utilisateurs (annuaire actif)', to_confirm_n: '{n} à confirmer',
    pending_codes: 'Codes en attente', see_codes: 'Voir les codes locaux',
    connect_app: 'Brancher votre application',
    connect_app_desc: 'Changez uniquement l’endpoint : votre code Cognito reste le même, en local comme en production.',
    copy_config: 'Copier la configuration', configuration: 'Configuration',
    no_pool_env: 'Aucun annuaire actif : créez un annuaire et une application.',
    start_title: 'Par où commencer ?',
    step1: 'Créez un utilisateur ou utilisez un compte du seed.',
    step2: 'Récupérez son code dans « Codes locaux », comme un email reçu.',
    step3: 'Testez la connexion et lisez les jetons dans le testeur.',
    open_tester: 'Ouvrir le testeur de connexion', recent_activity: 'Activité récente',
    no_activity: 'Aucune activité pour l’instant', no_activity_sub: 'connectez-vous ou inscrivez un utilisateur',
    new_pool: 'Nouvel annuaire', users_label: 'Utilisateurs', applications: 'Applications',
    groups_label: 'Groupes', mfa: 'Double authentification', mfa_off: 'Désactivée',
    mfa_optional: 'Optionnelle', mfa_on: 'Obligatoire', password_policy: 'Mot de passe',
    activate: 'Activer', active: 'Annuaire actif', copy_id: 'Copier l’identifiant', pool_id: 'Identifiant de l’annuaire',
    clients_title: 'Applications de l’annuaire actif', clients_desc: 'Chaque application qui se connecte a son identifiant. Le secret, quand il existe, n’est montré qu’à la création.',
    new_client: 'Nouvelle application', client_col: 'Application', id_col: 'Identifiant',
    secret_col: 'Secret', flows_col: 'Connexions autorisées', durations_col: 'Durées',
    secret_yes_once: 'Oui (affiché une fois)', secret_no: 'Non', no_clients: 'Aucune application dans cet annuaire. Créez-en une pour connecter votre code.',
    pool_create: 'Nouvel annuaire', pool_edit: 'Modifier l’annuaire',
    pool_form_desc: 'Un annuaire isolé, avec ses propres clés de signature. Équivalent AWS : CreateUserPool.',
    pool_name_ph: 'mon-application', mfa_help: 'Optionnelle : chaque utilisateur peut l’activer. Obligatoire : tout le monde doit l’enrôler.',
    min_length: 'Longueur minimale du mot de passe', require_upper: 'Au moins une majuscule',
    require_lower: 'Au moins une minuscule', require_numbers: 'Au moins un chiffre',
    require_symbols: 'Au moins un symbole', policy_label: 'Politique de mot de passe',
    delete_pool_title: 'Supprimer cet annuaire ?',
    delete_pool_warn: 'Suppression en cascade et définitive : applications, utilisateurs, groupes et codes de « {name} » seront effacés.',
    type_name_confirm: 'Retapez le nom de l’annuaire pour confirmer', delete_forever: 'Supprimer définitivement',
    pool_created: 'Annuaire créé', pool_saved: 'Annuaire enregistré',
    pool_deleted: 'Annuaire supprimé', pool_activated: 'Annuaire actif : {name}',
    client_create: 'Nouvelle application', client_edit: 'Modifier l’application',
    client_form_desc: 'Équivalent AWS : app client. Choisissez comment cette application peut connecter les utilisateurs.',
    client_name_ph: 'web', generate_secret: 'Générer un secret client',
    generate_secret_help: 'Utile côté serveur (SecretHash). Il sera affiché une seule fois, juste après la création.',
    flows_label: 'Connexions autorisées (flux)',
    flow_password: 'Email + mot de passe', flow_password_desc: 'ALLOW_USER_PASSWORD_AUTH — le plus simple pour tester.',
    flow_srp: 'Mot de passe sans l’envoyer (SRP)', flow_srp_desc: 'ALLOW_USER_SRP_AUTH — le mot de passe ne transite pas en clair.',
    flow_admin: 'Connexion par le serveur (admin)', flow_admin_desc: 'ALLOW_ADMIN_USER_PASSWORD_AUTH — votre backend connecte l’utilisateur.',
    flow_refresh: 'Session longue (refresh token)', flow_refresh_desc: 'ALLOW_REFRESH_TOKEN_AUTH — renouveler la session sans ressaisir le mot de passe.',
    access_ttl: 'Durée du jeton d’accès (minutes)', access_ttl_help: 'Cognito accepte de 5 minutes à 1 jour.',
    refresh_ttl: 'Durée de session (jours)', refresh_ttl_help: 'Durée du refresh token, de 1 à 3650 jours.',
    secret_once_title: 'Secret de l’application — affiché une seule fois',
    secret_once_warn: 'Copiez-le maintenant dans votre configuration locale. Il ne sera plus jamais réaffiché ; en cas de perte, créez une nouvelle application.',
    secret_done: 'J’ai copié le secret', client_secret: 'Secret client',
    client_delete_title: 'Supprimer cette application ?', client_delete_warn: '« {name} » ne pourra plus connecter personne. Les utilisateurs et leurs sessions existantes ne sont pas supprimés.',
    client_created: 'Application créée', client_saved: 'Application enregistrée', client_deleted: 'Application supprimée',
    search_ph: 'Rechercher un nom ou un email…', all_statuses: 'Tous les statuts',
    export_csv: 'Exporter en CSV', create_user: 'Créer un utilisateur', user_col: 'Utilisateur',
    status_col: 'Statut', mfa_col: 'Double auth.', last_login: 'Dernière connexion', open: 'Ouvrir',
    no_users_match: 'Aucun utilisateur ne correspond. Essayez un autre filtre, ou créez un compte de test.',
    totp_active: 'TOTP actif', no_mfa: 'Non', csv_exported: 'CSV téléchargé ({n} utilisateurs)',
    user_create_title: 'Créer un utilisateur de test',
    user_create_desc: 'Choisissez un mot de passe permanent (connexion immédiate) ou temporaire (invitation, changement forcé à la première connexion).',
    password_kind: 'Type de mot de passe', permanent: 'Permanent', temporary: 'Temporaire (invitation)',
    permanent_help: 'L’utilisateur se connecte directement avec ce mot de passe.',
    temporary_help: 'Statut FORCE_CHANGE_PASSWORD : l’invitation apparaît dans « Codes locaux ». Laissez le mot de passe vide pour en générer un.',
    password_optional_temp: 'Mot de passe temporaire (vide = généré)', user_name_ph: 'Marie Dupont',
    user_email_ph: 'marie@exemple.fr', no_groups_yet: 'Aucun groupe dans cet annuaire.',
    user_created: 'Utilisateur créé', user_saved: 'Utilisateur enregistré', user_deleted: 'Utilisateur supprimé',
    edit_user: 'Modifier', save_changes: 'Enregistrer les modifications',
    confirm_user: 'Confirmer le compte', disable_user: 'Désactiver', enable_user: 'Réactiver',
    reset_password: 'Réinitialiser le mot de passe', signout_all: 'Déconnecter partout',
    set_password: 'Définir un mot de passe', delete_user: 'Supprimer le compte',
    created_at: 'Créé', username_label: 'Nom d’utilisateur (username)', sub_label: 'Identifiant (sub)',
    mfa_enrolled: 'TOTP actif', mfa_not_enrolled: 'Non enrôlée', none: 'aucun',
    action_done: 'Action effectuée', confirm_action_title: 'Confirmer cette action ?',
    confirm_user_msg: 'Confirmer le compte de {email} ? Il pourra se connecter immédiatement.',
    disable_msg: 'Désactiver {email} ? Il ne pourra plus se connecter tant qu’il n’est pas réactivé.',
    enable_msg: 'Réactiver {email} ? Il pourra à nouveau se connecter.',
    reset_msg: 'Réinitialiser le mot de passe de {email} ? Un code de réinitialisation apparaîtra dans « Codes locaux ».',
    signout_msg: 'Déconnecter {email} partout ? Toutes ses sessions (refresh tokens) seront révoquées.',
    delete_user_msg: 'Supprimer définitivement le compte de {email} ? Cette action est irréversible.',
    set_password_title: 'Définir un mot de passe', new_password: 'Nouveau mot de passe',
    permanent_password: 'Mot de passe permanent', temporary_password: 'Temporaire (changement forcé à la prochaine connexion)',
    apply: 'Appliquer', password_set: 'Mot de passe défini',
    new_group: 'Nouveau groupe', members_n: '{n} membre(s)', precedence: 'Précédence',
    precedence_help: 'Plus le nombre est petit, plus le groupe est prioritaire quand un utilisateur appartient à plusieurs groupes.',
    appears_in: 'apparaît dans cognito:groups', manage_members: 'Gérer les membres',
    no_groups: 'Aucun groupe dans cet annuaire. Créez-en un, par exemple « support » ou « finance ».',
    group_help_title: 'À quoi sert un groupe ?',
    group_help_desc: 'Votre application lit les groupes dans le jeton de connexion pour décider des droits. Par exemple, super-admin ouvre l’administration, support et finance ouvrent des parties limitées.',
    group_create: 'Nouveau groupe', group_edit: 'Modifier le groupe',
    group_name_ph: 'support', group_name_help: 'Le nom est définitif : il apparaît tel quel dans les jetons. Pour renommer, créez un nouveau groupe.',
    group_delete_title: 'Supprimer ce groupe ?', group_delete_warn: '« {name} » disparaîtra des jetons des utilisateurs concernés. Les comptes eux-mêmes sont conservés.',
    group_created: 'Groupe créé', group_saved: 'Groupe enregistré', group_deleted: 'Groupe supprimé',
    members_of: 'Membres de « {name} »', members_help: 'Cochez les utilisateurs qui appartiennent à ce groupe. L’enregistrement met à jour chaque fiche utilisateur.',
    save_members: 'Enregistrer les membres', members_saved: 'Membres enregistrés', no_users_yet: 'Aucun utilisateur dans cet annuaire.',
    local_box: 'Boîte locale', codes_desc: 'Ces codes sont aussi dans les logs et, si configuré, dans Mailpit. Ils expirent comme les vrais.',
    type_col: 'Type', for_col: 'Pour', code_col: 'Code', expires_col: 'Expiration', used: 'Utilisé',
    no_codes: 'Aucun code pour l’instant. Inscrivez un utilisateur ou demandez une réinitialisation pour en générer un.',
    login_title: 'Se connecter', mfa_title: 'Double authentification', login_success: 'Connexion réussie',
    tester_help: 'Parcours réel contre le serveur local, avec l’application choisie ci-dessous.',
    client_label: 'Application (app client)', sign_in: 'Se connecter',
    mfa_challenge_help: 'Le serveur répond un challenge SOFTWARE_TOKEN_MFA : saisissez le code de votre application d’authentification.',
    code_6: 'Code à 6 chiffres', validate: 'Valider', restart: 'Recommencer',
    tokens_issued: 'Jetons émis : identité, accès et session (refresh). Votre application vérifie la signature avec les clés publiques de l’annuaire.',
    redo_test: 'Refaire un test', claims_title: 'Ce que contient le jeton d’identité',
    claims_desc: 'Les « claims » que votre application lit après vérification de la signature RS256.',
    id_token_placeholder: 'Le jeton d’identité réel apparaîtra ici après connexion.',
    claims_placeholder: '(connectez-vous pour voir les claims réels)',
    no_client: 'Aucune application dans cet annuaire.', login_refused: 'Connexion refusée.', code_refused: 'Code refusé.',
    new_password_note: 'Le serveur demande un nouveau mot de passe (challenge NEW_PASSWORD_REQUIRED, mot de passe temporaire). Le testeur ne gère pour l’instant que le challenge MFA : connectez-vous via votre application pour terminer ce parcours.',
    enrolement_title: 'Activer la double authentification',
    enrolement_help: 'Cet annuaire exige la double authentification et ce compte n’est pas encore enrôlé. Scannez le QR code avec votre application d’authentification (Google Authenticator, Aegis…), puis saisissez le code à 6 chiffres qu’elle affiche.',
    enrolement_volontaire_help: 'Scannez le QR code avec votre application d’authentification (Google Authenticator, Aegis…), puis saisissez le code à 6 chiffres qu’elle affiche pour activer la double authentification sur ce compte.',
    enrolement_secret: 'Ou saisissez ce secret à la main dans l’application :',
    enrolement_copier_secret: 'Copier le secret', enrolement_copier_lien: 'Copier le lien otpauth',
    enrolement_valider: 'Valider et terminer',
    enrolement_activer: 'Activer la double authentification (TOTP) pour ce compte',
    enrolement_fait: 'Double authentification activée : la prochaine connexion demandera le code de votre application.',
    enrolement_code_refuse: 'Code refusé : vérifiez le code affiché par l’application et réessayez, le QR code reste valable.',
    seed_state: 'État du seed', seed_applied: 'Fichier appliqué au démarrage', seed_none: 'Aucun seed configuré',
    seed_desc: 'Idempotent : redémarrer ne duplique rien et n’écrase pas les mots de passe modifiés.',
    export_seed: 'Exporter le seed YAML', download_yaml: 'Télécharger le YAML', copy_yaml: 'Copier le YAML',
    seed_export_help: 'Export de l’état courant (annuaires, applications sans secret réel, groupes, utilisateurs sans mot de passe) pour repartir d’un fichier propre.',
    seed_exported: 'Seed YAML exporté', applied_state: 'État appliqué',
    pools_users_groups: '{pools} annuaire(s) · {users} utilisateur(s) · {groups} groupe(s)',
    real_db_state: 'état réel de la base locale',
    code_delivery: 'Livraison des codes', logs_always: 'Logs du conteneur (toujours)',
    mailpit_label: 'Email local via Mailpit', dev_endpoint_label: 'Endpoint dev /_dev/codes pour les tests automatisés',
    disabled_default: 'désactivé par défaut', local_data: 'Données locales', database: 'Base',
    seed_label: 'Seed', endpoint_label: 'Endpoint', version_label: 'Version',
    reset_title: 'Réinitialisation complète',
    reset_desc: 'Efface toutes les données locales puis réapplique le seed. Utile pour repartir d’un état propre entre deux tests.',
    reset_button: 'Réinitialiser les données', reset_confirm_title: 'Tout effacer et repartir du seed ?',
    reset_warn: 'Tous les annuaires, utilisateurs, groupes et codes créés localement seront supprimés. Seul le seed sera réappliqué.',
    type_reset: 'Tapez RESET pour confirmer', reset_done: 'Données réinitialisées, seed réappliqué',
    reminder_title: 'Rappel', reminder_desc: 'Cette console administre des comptes de test sur votre machine. Elle n’a pas vocation à être exposée ni utilisée en production.',
    help_secret_title: 'SecretHash : prouver que c’est bien votre serveur',
    help_secret_body: 'Si une application a un secret, chaque appel de connexion doit inclure un SecretHash : HMAC-SHA256 de « username + clientId », signé avec le secret, encodé en base64. Sans secret (application publique, ex. mobile/web), aucun SecretHash n’est demandé. Le secret n’est affiché qu’à la création : notez-le tout de suite.',
    help_challenge_title: 'Challenges : quand la connexion demande une étape de plus',
    help_challenge_body: 'Après le mot de passe, le serveur peut répondre un « challenge » au lieu des jetons : SOFTWARE_TOKEN_MFA (code de l’application d’authentification) ou NEW_PASSWORD_REQUIRED (mot de passe temporaire à remplacer). Votre code renvoie la session reçue avec la réponse au challenge, puis reçoit les jetons.',
    help_jwks_title: 'JWKS : vérifier les jetons sans appeler le serveur',
    help_jwks_body: 'Chaque annuaire publie ses clés publiques RS256 à l’adresse ci-dessous. Votre application les télécharge, vérifie la signature des jetons et lit les claims (sub, email, cognito:groups…) sans aller-retour réseau à chaque requête.',
    copy_jwks: 'Copier l’URL JWKS', jwks_url: 'URL JWKS',
    help_precedence_title: 'Précédence des groupes',
    help_precedence_body: 'Un utilisateur peut appartenir à plusieurs groupes ; ils apparaissent tous dans cognito:groups. La précédence (plus petit = prioritaire) sert à départager, par exemple pour choisir le rôle principal ou un groupe IAM par défaut.',
    help_flows_title: 'Flux de connexion autorisés',
    help_flows_body: 'Chaque application déclare comment elle peut connecter les utilisateurs : email + mot de passe (simple), SRP (mot de passe jamais envoyé en clair), admin (votre serveur connecte l’utilisateur) et refresh token (session longue). N’activez que ce que votre code utilise vraiment.',
    help_temp_title: 'Mot de passe temporaire et invitation',
    help_temp_body: 'Un utilisateur créé en « temporaire » reçoit une invitation (visible dans Codes locaux) et le statut FORCE_CHANGE_PASSWORD. À la première connexion, le serveur répond le challenge NEW_PASSWORD_REQUIRED : il choisit son vrai mot de passe, puis reçoit ses jetons.',
  },
  en: {
    nav_dashboard: 'Overview', nav_dashboard_sub: 'Local service status',
    nav_pools: 'Directories', nav_pools_sub: 'User pools',
    nav_users: 'Users', nav_users_sub: 'Accounts and statuses',
    nav_groups: 'Groups', nav_groups_sub: 'Roles inside tokens',
    nav_codes: 'Local codes', nav_codes_sub: 'Confirmation, reset, invite',
    nav_testeur: 'Sign-in tester', nav_testeur_sub: 'Login, MFA, decoded tokens',
    nav_seed: 'Seed data', nav_seed_sub: 'State declared at startup',
    nav_reglages: 'Local settings', nav_reglages_sub: 'Code delivery, reset',
    nav_aide: 'Help', nav_aide_sub: 'Cognito concepts, simply',
    nav_avance: 'Advanced features', nav_avance_sub: 'Attributes, import, devices, tags',
    title_avance: 'Advanced features', desc_avance: 'Custom attributes, CSV import, trusted devices, tags and simulated resources of the active directory.',
    avance_custom: 'Custom attributes (custom:*)', avance_custom_desc: 'Your application schema. Values appear in GetUser and tokens.',
    avance_no_custom: 'No custom attribute in this directory.',
    avance_add_attr: 'Add attribute', avance_attr_name: 'Name (without custom:)', avance_attr_type: 'Type',
    avance_mutable: 'Mutable by the user', avance_tags: 'Pool tags (TagResource)',
    avance_tags_desc: 'key=value labels, one per line. Local ARN:',
    avance_save_tags: 'Save tags', avance_import: 'CSV user import',
    avance_import_desc: 'Paste a CSV (GetCSVHeader header). Imported users are FORCE_CHANGE_PASSWORD, invite in Local codes.',
    avance_import_run: 'Run import', avance_jobs: 'Recent import jobs',
    avance_devices: 'Trusted devices', avance_devices_desc: 'Known devices of a user (remembered = MFA bypassed).',
    avance_devices_load: 'Show devices', avance_no_devices: 'No device for this user.',
    avance_forget: 'Forget', avance_resources: 'Domains, resource servers, identity providers (simulated)',
    avance_domain: 'Domain', avance_rs: 'Resource server (identifier, name, comma-separated scopes)',
    avance_idp: 'Identity provider (name, type)', avance_sms_note: 'Simulated SMS MFA: SMS codes appear in Local codes, nothing is really sent.',
    avance_saved: 'Saved', avance_import_done: 'Import done: {n} imported',
    nav_extensions: 'Extensions', nav_extensions_sub: 'Hosted UI, OIDC, federation, passkeys',
    title_extensions: 'Extensions', desc_extensions: 'Hosted pages, OAuth2/OIDC, simulated providers, trigger webhooks, identity pools and passkeys — all local.',
    ext_oidc: 'Hosted UI and OIDC', ext_oidc_desc: 'Discovery, authorize, token, userInfo and hosted sign-in pages for the active pool.',
    ext_clients: 'OAuth clients', ext_idp: 'Simulated identity providers', ext_webhooks: 'Trigger webhooks (simulated LambdaConfig)',
    ext_webhooks_desc: 'One trigger=URL line per webhook (pre-signup, post-confirmation, pre-authentication, post-authentication, custom-message, user-migration, define-auth-challenge, create-auth-challenge, verify-auth-challenge).',
    ext_save_webhooks: 'Save webhooks', ext_identity: 'Simulated identity pools',
    ext_identity_desc: 'GetId, GetOpenIdToken and fake temporary credentials (never accepted by AWS), roles by group/claim.',
    ext_identity_name: 'New identity pool name', ext_allow_guest: 'Guest identities allowed',
    ext_passkeys: 'Passkeys and federated identities', ext_no_passkey: 'No passkey or federated identity yet.',
    ext_simulated_note: 'Local simulations: unsigned SAML, fake credentials, no external calls.',
    title_dashboard: 'Overview', desc_dashboard: 'Your local Cognito, at a glance.',
    title_pools: 'Directories', desc_pools: 'Each directory (user pool) is isolated, with its own apps, users and signing keys.',
    title_users: 'Users', desc_users: 'Accounts in the selected pool, their status and groups.',
    title_groups: 'Groups', desc_groups: 'Groups become roles inside tokens (cognito:groups claim).',
    title_codes: 'Local codes', desc_codes: 'In production these codes would go by email or SMS. Here they stay on your machine.',
    title_testeur: 'Sign-in tester', desc_testeur: 'Try a real flow: password, two-factor, then the decoded tokens.',
    title_seed: 'Seed data', desc_seed: 'The state declared in your YAML file, applied at every startup.',
    title_reglages: 'Local settings', desc_reglages: 'Development-only settings — none of this exists in real Cognito.',
    title_aide: 'Help', desc_aide: 'The Cognito concepts that come up most often, explained simply.',
    loading: 'Loading local data…',
    search_global: 'Global search', search_global_ph: 'Pool, user, group, screen…',
    search_no_result: 'No result for this search.', search_hint: 'Ctrl+K',
    kind_pool: 'Directory', kind_user: 'User', kind_group: 'Group', kind_view: 'Screen',
    all_groups: 'All groups', pending_codes_user: 'Pending codes ({n})',
    codes_filtered: 'Codes for {email}', clear_filter: 'Show all',
    no_codes_user: 'No pending code for this user.',
    empty_pools: 'No user pool yet. Create one to get started.', api_unreachable: 'Internal API unreachable: is the Go binary running?',
    retry: 'Retry', no_pool: 'No user pool yet. Create one to get started, or start with a YAML seed.',
    active_directory: 'Active directory (user pool)', local_only: 'Local development only',
    local_only_desc: 'Do not expose, do not use in production.',
    theme: 'Theme', theme_system: 'System', theme_light: 'Light', theme_dark: 'Dark', language: 'Language',
    cancel: 'Cancel', save: 'Save', create: 'Create', edit: 'Edit', delete: 'Delete',
    close: 'Close', copy: 'Copy', copied: '{label} copied to clipboard', confirm: 'Confirm',
    refresh: 'Refresh', name: 'Name', email: 'Email', password: 'Password', description: 'Description',
    error_generic: 'The operation failed. Check the values and try again.', saving: 'Saving…',
    need_pool: 'First create a directory (Directories tab), then come back here.',
    service: 'Service', online: '● Online', user_pools_stat: 'Directories',
    users_active: 'Users (active directory)', to_confirm_n: '{n} to confirm',
    pending_codes: 'Pending codes', see_codes: 'View local codes',
    connect_app: 'Connect your application',
    connect_app_desc: 'Only change the endpoint: your Cognito code stays the same, locally and in production.',
    copy_config: 'Copy configuration', configuration: 'Configuration',
    no_pool_env: 'No active directory: create a user pool and an app.',
    start_title: 'Where to start?',
    step1: 'Create a user or use a seed account.',
    step2: 'Pick up its code in “Local codes”, like a received email.',
    step3: 'Test sign-in and read the tokens in the tester.',
    open_tester: 'Open the sign-in tester', recent_activity: 'Recent activity',
    no_activity: 'No activity yet', no_activity_sub: 'sign in or register a user',
    new_pool: 'New user pool', users_label: 'Users', applications: 'Apps',
    groups_label: 'Groups', mfa: 'Two-factor authentication', mfa_off: 'Off',
    mfa_optional: 'Optional', mfa_on: 'Required', password_policy: 'Password',
    activate: 'Activate', active: 'Active directory', copy_id: 'Copy ID', pool_id: 'Pool ID',
    clients_title: 'Apps in the active pool', clients_desc: 'Every app that signs in has its own ID. The secret, when there is one, is shown only at creation.',
    new_client: 'New app', client_col: 'App', id_col: 'ID',
    secret_col: 'Secret', flows_col: 'Allowed sign-ins', durations_col: 'Lifetimes',
    secret_yes_once: 'Yes (shown once)', secret_no: 'No', no_clients: 'No app in this directory yet. Create one to connect your code.',
    pool_create: 'New user pool', pool_edit: 'Edit user pool',
    pool_form_desc: 'An isolated directory with its own signing keys. AWS equivalent: CreateUserPool.',
    pool_name_ph: 'my-application', mfa_help: 'Optional: each user can enable it. Required: everyone must enroll.',
    min_length: 'Minimum password length', require_upper: 'At least one uppercase letter',
    require_lower: 'At least one lowercase letter', require_numbers: 'At least one digit',
    require_symbols: 'At least one symbol', policy_label: 'Password policy',
    delete_pool_title: 'Delete this user pool?',
    delete_pool_warn: 'Cascading, permanent deletion: apps, users, groups and codes of “{name}” will be erased.',
    type_name_confirm: 'Retype the pool name to confirm', delete_forever: 'Delete permanently',
    pool_created: 'User pool created', pool_saved: 'User pool saved',
    pool_deleted: 'User pool deleted', pool_activated: 'Active directory: {name}',
    client_create: 'New app', client_edit: 'Edit app',
    client_form_desc: 'AWS equivalent: app client. Choose how this app may sign users in.',
    client_name_ph: 'web', generate_secret: 'Generate a client secret',
    generate_secret_help: 'Useful server-side (SecretHash). It will be shown exactly once, right after creation.',
    flows_label: 'Allowed sign-ins (flows)',
    flow_password: 'Email + password', flow_password_desc: 'ALLOW_USER_PASSWORD_AUTH — simplest for testing.',
    flow_srp: 'Password without sending it (SRP)', flow_srp_desc: 'ALLOW_USER_SRP_AUTH — the password never travels in clear text.',
    flow_admin: 'Server-side sign-in (admin)', flow_admin_desc: 'ALLOW_ADMIN_USER_PASSWORD_AUTH — your backend signs the user in.',
    flow_refresh: 'Long session (refresh token)', flow_refresh_desc: 'ALLOW_REFRESH_TOKEN_AUTH — renew the session without retyping the password.',
    access_ttl: 'Access token lifetime (minutes)', access_ttl_help: 'Cognito accepts 5 minutes to 1 day.',
    refresh_ttl: 'Session lifetime (days)', refresh_ttl_help: 'Refresh token lifetime, 1 to 3650 days.',
    secret_once_title: 'App secret — shown exactly once',
    secret_once_warn: 'Copy it now into your local configuration. It will never be shown again; if lost, create a new app.',
    secret_done: 'I copied the secret', client_secret: 'Client secret',
    client_delete_title: 'Delete this app?', client_delete_warn: '“{name}” will no longer sign anyone in. Users and their existing sessions are not deleted.',
    client_created: 'App created', client_saved: 'App saved', client_deleted: 'App deleted',
    search_ph: 'Search a name or email…', all_statuses: 'All statuses',
    export_csv: 'Export CSV', create_user: 'Create a user', user_col: 'User',
    status_col: 'Status', mfa_col: 'Two-factor', last_login: 'Last sign-in', open: 'Open',
    no_users_match: 'No user matches. Try another filter, or create a test account.',
    totp_active: 'TOTP on', no_mfa: 'No', csv_exported: 'CSV downloaded ({n} users)',
    user_create_title: 'Create a test user',
    user_create_desc: 'Choose a permanent password (immediate sign-in) or a temporary one (invite, forced change at first sign-in).',
    password_kind: 'Password type', permanent: 'Permanent', temporary: 'Temporary (invite)',
    permanent_help: 'The user signs in directly with this password.',
    temporary_help: 'FORCE_CHANGE_PASSWORD status: the invite appears in “Local codes”. Leave the password empty to generate one.',
    password_optional_temp: 'Temporary password (empty = generated)', user_name_ph: 'Jane Doe',
    user_email_ph: 'jane@example.com', no_groups_yet: 'No group in this directory.',
    user_created: 'User created', user_saved: 'User saved', user_deleted: 'User deleted',
    edit_user: 'Edit', save_changes: 'Save changes',
    confirm_user: 'Confirm account', disable_user: 'Disable', enable_user: 'Re-enable',
    reset_password: 'Reset password', signout_all: 'Sign out everywhere',
    set_password: 'Set a password', delete_user: 'Delete account',
    created_at: 'Created', username_label: 'Username', sub_label: 'ID (sub)',
    mfa_enrolled: 'TOTP on', mfa_not_enrolled: 'Not enrolled', none: 'none',
    action_done: 'Action done', confirm_action_title: 'Confirm this action?',
    confirm_user_msg: 'Confirm the account of {email}? They will be able to sign in immediately.',
    disable_msg: 'Disable {email}? They will not be able to sign in until re-enabled.',
    enable_msg: 'Re-enable {email}? They will be able to sign in again.',
    reset_msg: 'Reset the password of {email}? A reset code will appear in “Local codes”.',
    signout_msg: 'Sign {email} out everywhere? All their sessions (refresh tokens) will be revoked.',
    delete_user_msg: 'Permanently delete the account of {email}? This cannot be undone.',
    set_password_title: 'Set a password', new_password: 'New password',
    permanent_password: 'Permanent password', temporary_password: 'Temporary (forced change at next sign-in)',
    apply: 'Apply', password_set: 'Password set',
    new_group: 'New group', members_n: '{n} member(s)', precedence: 'Precedence',
    precedence_help: 'The smaller the number, the higher the priority when a user belongs to several groups.',
    appears_in: 'appears in cognito:groups', manage_members: 'Manage members',
    no_groups: 'No group in this directory. Create one, e.g. “support” or “finance”.',
    group_help_title: 'What is a group for?',
    group_help_desc: 'Your app reads groups from the sign-in token to decide permissions. For example, super-admin opens administration, support and finance open limited areas.',
    group_create: 'New group', group_edit: 'Edit group',
    group_name_ph: 'support', group_name_help: 'The name is final: it appears as-is in tokens. To rename, create a new group.',
    group_delete_title: 'Delete this group?', group_delete_warn: '“{name}” will disappear from the tokens of its members. The accounts themselves are kept.',
    group_created: 'Group created', group_saved: 'Group saved', group_deleted: 'Group deleted',
    members_of: 'Members of “{name}”', members_help: 'Tick the users who belong to this group. Saving updates each user record.',
    save_members: 'Save members', members_saved: 'Members saved', no_users_yet: 'No user in this directory.',
    local_box: 'Local inbox', codes_desc: 'These codes are also in the logs and, if configured, in Mailpit. They expire like the real ones.',
    type_col: 'Type', for_col: 'For', code_col: 'Code', expires_col: 'Expires', used: 'Used',
    no_codes: 'No code yet. Register a user or request a reset to generate one.',
    login_title: 'Sign in', mfa_title: 'Two-factor authentication', login_success: 'Signed in',
    tester_help: 'Real flow against the local server, with the app chosen below.',
    client_label: 'App (app client)', sign_in: 'Sign in',
    mfa_challenge_help: 'The server replies with a SOFTWARE_TOKEN_MFA challenge: enter the code from your authenticator app.',
    code_6: '6-digit code', validate: 'Validate', restart: 'Start over',
    tokens_issued: 'Tokens issued: ID, access and session (refresh). Your app verifies the signature with the pool public keys.',
    redo_test: 'Run another test', claims_title: 'What the ID token contains',
    claims_desc: 'The “claims” your app reads after verifying the RS256 signature.',
    id_token_placeholder: 'The real ID token will appear here after sign-in.',
    claims_placeholder: '(sign in to see the real claims)',
    no_client: 'No app in this directory.', login_refused: 'Sign-in refused.', code_refused: 'Code refused.',
    new_password_note: 'The server asks for a new password (NEW_PASSWORD_REQUIRED challenge, temporary password). The tester currently handles only the MFA challenge: sign in through your app to finish this flow.',
    enrolement_title: 'Enable two-factor authentication',
    enrolement_help: 'This directory requires two-factor authentication and this account is not enrolled yet. Scan the QR code with your authenticator app (Google Authenticator, Aegis…), then enter the 6-digit code it shows.',
    enrolement_volontaire_help: 'Scan the QR code with your authenticator app (Google Authenticator, Aegis…), then enter the 6-digit code it shows to enable two-factor authentication on this account.',
    enrolement_secret: 'Or type this secret manually into the app:',
    enrolement_copier_secret: 'Copy secret', enrolement_copier_lien: 'Copy otpauth link',
    enrolement_valider: 'Validate and finish',
    enrolement_activer: 'Enable two-factor authentication (TOTP) for this account',
    enrolement_fait: 'Two-factor authentication enabled: the next sign-in will ask for the code from your app.',
    enrolement_code_refuse: 'Code refused: check the code shown by the app and try again, the QR code stays valid.',
    seed_state: 'Seed state', seed_applied: 'File applied at startup', seed_none: 'No seed configured',
    seed_desc: 'Idempotent: restarting duplicates nothing and does not overwrite changed passwords.',
    export_seed: 'Export seed YAML', download_yaml: 'Download YAML', copy_yaml: 'Copy YAML',
    seed_export_help: 'Export of the current state (pools, apps without real secrets, groups, users without passwords) to start again from a clean file.',
    seed_exported: 'Seed YAML exported', applied_state: 'Applied state',
    pools_users_groups: '{pools} pool(s) · {users} user(s) · {groups} group(s)',
    real_db_state: 'real state of the local database',
    code_delivery: 'Code delivery', logs_always: 'Container logs (always)',
    mailpit_label: 'Local email via Mailpit', dev_endpoint_label: 'Dev endpoint /_dev/codes for automated tests',
    disabled_default: 'disabled by default', local_data: 'Local data', database: 'Database',
    seed_label: 'Seed', endpoint_label: 'Endpoint', version_label: 'Version',
    reset_title: 'Full reset',
    reset_desc: 'Erases all local data then reapplies the seed. Handy to start clean between tests.',
    reset_button: 'Reset data', reset_confirm_title: 'Erase everything and restart from the seed?',
    reset_warn: 'All locally created pools, users, groups and codes will be deleted. Only the seed will be reapplied.',
    type_reset: 'Type RESET to confirm', reset_done: 'Data reset, seed reapplied',
    reminder_title: 'Reminder', reminder_desc: 'This console manages test accounts on your machine. It must not be exposed or used in production.',
    help_secret_title: 'SecretHash: proving it is really your server',
    help_secret_body: 'If an app has a secret, every sign-in call must include a SecretHash: HMAC-SHA256 of “username + clientId”, keyed with the secret, base64-encoded. Without a secret (public app, e.g. mobile/web), no SecretHash is required. The secret is shown only at creation: write it down right away.',
    help_challenge_title: 'Challenges: when sign-in needs one more step',
    help_challenge_body: 'After the password, the server may reply with a “challenge” instead of tokens: SOFTWARE_TOKEN_MFA (authenticator code) or NEW_PASSWORD_REQUIRED (temporary password to replace). Your code sends back the received session with the challenge answer, then receives the tokens.',
    help_jwks_title: 'JWKS: verify tokens without calling the server',
    help_jwks_body: 'Each pool publishes its RS256 public keys at the address below. Your app downloads them, verifies token signatures and reads claims (sub, email, cognito:groups…) without a network round-trip per request.',
    copy_jwks: 'Copy JWKS URL', jwks_url: 'JWKS URL',
    help_precedence_title: 'Group precedence',
    help_precedence_body: 'A user can belong to several groups; they all appear in cognito:groups. Precedence (smaller = higher priority) breaks ties, e.g. to pick the main role or a default IAM group.',
    help_flows_title: 'Allowed sign-in flows',
    help_flows_body: 'Each app declares how it may sign users in: email + password (simple), SRP (password never sent in clear text), admin (your server signs the user in) and refresh token (long session). Enable only what your code really uses.',
    help_temp_title: 'Temporary password and invite',
    help_temp_body: 'A user created as “temporary” receives an invite (visible in Local codes) and the FORCE_CHANGE_PASSWORD status. At first sign-in the server replies with the NEW_PASSWORD_REQUIRED challenge: they choose their real password, then receive their tokens.',
  },
}

const lang = ref<Lang>((localStorage.getItem('gognito-lang') as Lang) || 'fr')
watch(lang, (l) => { localStorage.setItem('gognito-lang', l); document.documentElement.lang = l })
function t(key: string, vars?: Record<string, string | number>): string {
  let s = messages[lang.value][key] ?? messages.fr[key] ?? key
  if (vars) for (const [k, v] of Object.entries(vars)) s = s.replaceAll(`{${k}}`, String(v))
  return s
}

const themeMode = ref<'system' | 'light' | 'dark'>(
  (localStorage.getItem('gognito-theme') as 'system' | 'light' | 'dark') || 'system',
)
const systemDark = ref(window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false)
const mediaQuery = window.matchMedia?.('(prefers-color-scheme: dark)')
const onMedia = (e: MediaQueryListEvent) => { systemDark.value = e.matches }
mediaQuery?.addEventListener?.('change', onMedia)
watch(themeMode, (m) => localStorage.setItem('gognito-theme', m))
const dark = computed(() => themeMode.value === 'dark' || (themeMode.value === 'system' && systemDark.value))

const route = useRoute()
const router = useRouter()
const view = computed<View>(() =>
  (VIEWS as readonly string[]).includes(String(route.name)) ? (route.name as View) : 'dashboard',
)
function go(v: View) { void router.push({ name: v }) }
const toast = ref('')
const chargement = ref(true)
const erreurApi = ref('')
const pools = ref<Pool[]>([])
const clients = ref<AppClient[]>([])
const users = ref<User[]>([])
const groups = ref<Group[]>([])
const codes = ref<LocalCode[]>([])
const vueEnsemble = ref<VueEnsemble | null>(null)
const selectedPool = ref<Pool | null>(null)
const search = ref('')
const statusFilter = ref('__all__')
const groupFilter = ref('__all__')
const codesFilter = ref('')
const selectedUser = ref<User | null>(null)
let loadedPoolId = ''

const testEmail = ref('nicolas@exemple.fr')
const testPassword = ref('Owner!2026')
const testClientId = ref('')
const testStep = ref<'login' | 'mfa' | 'enrolement' | 'tokens'>('login')
const testCode = ref('')
const testError = ref('')
const testSession = ref('')
const testChallenge = ref('SOFTWARE_TOKEN_MFA')
const testJetons = ref<any>(null)
const testSecret = ref('')
const testEnrolementVolontaire = ref(false)
const testEnrole = ref(false)
const testOtpauth = computed(() => testSecret.value
  ? `otpauth://totp/${encodeURIComponent(`Gognito:${testEmail.value}`)}?secret=${testSecret.value}&issuer=Gognito`
  : '')
const testQrSvg = computed(() => testOtpauth.value ? renderSVG(testOtpauth.value, { ecc: 'M' }) : '')
// Enrôlement volontaire proposé après connexion si l'annuaire est en
// MFA optionnel et que le compte n'est pas encore enrôlé.
const testPeutEnroler = computed(() => selectedPool.value?.mfa === 'OPTIONAL' && !testEnrole.value
  && !users.value.find((u) => u.email === testEmail.value || u.username === testEmail.value)?.mfa)

const FLOW_DEFS = [
  { id: 'ALLOW_USER_PASSWORD_AUTH', label: 'flow_password', desc: 'flow_password_desc' },
  { id: 'ALLOW_USER_SRP_AUTH', label: 'flow_srp', desc: 'flow_srp_desc' },
  { id: 'ALLOW_ADMIN_USER_PASSWORD_AUTH', label: 'flow_admin', desc: 'flow_admin_desc' },
  { id: 'ALLOW_REFRESH_TOKEN_AUTH', label: 'flow_refresh', desc: 'flow_refresh_desc' },
]
function flowLabel(raw: string): string {
  const def = FLOW_DEFS.find((f) => f.id === raw)
  return def ? t(def.label) : raw
}
function mfaLabel(mfa: string): string {
  return mfa === 'ON' ? t('mfa_on') : mfa === 'OPTIONAL' ? t('mfa_optional') : t('mfa_off')
}

async function api(chemin: string, options?: RequestInit) {
  const reponse = await fetch(chemin, options)
  const corps = await reponse.json().catch(() => ({}))
  if (!reponse.ok) throw corps
  return corps
}
function apiJson(chemin: string, method: string, body?: unknown) {
  return api(chemin, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}
function erreurMessage(e: any): string {
  return typeof e?.erreur === 'string' && e.erreur ? e.erreur : t('error_generic')
}
const poolPath = () => `/_ui/api/pools/${encodeURIComponent(selectedPool.value!.id)}`

async function chargerPool() {
  if (!selectedPool.value) { clients.value = []; users.value = []; groups.value = []; loadedPoolId = ''; return }
  const id = encodeURIComponent(selectedPool.value.id)
  const [c, u, g] = await Promise.all([
    api(`/_ui/api/pools/${id}/clients`),
    api(`/_ui/api/pools/${id}/utilisateurs`),
    api(`/_ui/api/pools/${id}/groupes`),
  ])
  // Défense : un tableau null de l'API ne doit jamais blanchir la page.
  clients.value = (c.clients ?? []).map((cl: any) => ({ ...cl, flows: cl.flows ?? [], rawFlows: cl.rawFlows ?? [] }))
  users.value = (u.utilisateurs ?? []).map((usr: any) => ({ ...usr, groups: usr.groups ?? [], attributes: usr.attributes ?? {} }))
  groups.value = g.groupes ?? []
  loadedPoolId = selectedPool.value.id
  if (!clients.value.some((cl) => cl.id === testClientId.value)) {
    testClientId.value = clients.value[0]?.id ?? ''
  }
}

async function charger() {
  chargement.value = true; erreurApi.value = ''
  try {
    const [ve, p, co] = await Promise.all([
      api('/_ui/api/vue-ensemble'), api('/_ui/api/pools'), api('/_ui/api/codes'),
    ])
    vueEnsemble.value = ve; pools.value = p.pools ?? []; codes.value = co.codes ?? []
    const keepId = selectedPool.value?.id
    selectedPool.value = pools.value.find((p2: Pool) => p2.id === keepId) ?? pools.value[0] ?? null
    await chargerPool()
    if (selectedUser.value) {
      const fresh = users.value.find((u) => u.sub === selectedUser.value!.sub)
      if (fresh) { selectedUser.value = fresh; syncEditUser(fresh) } else selectedUser.value = null
    }
  } catch {
    erreurApi.value = t('api_unreachable')
  } finally { chargement.value = false }
}
onMounted(charger)
// Rafraîchissement après exécution d'un outil WebMCP (phase 7).
const rafraichirWebMCP = () => { charger().catch(() => {}) }
onMounted(() => window.addEventListener('gognito:rafraichir', rafraichirWebMCP))
onUnmounted(() => window.removeEventListener('gognito:rafraichir', rafraichirWebMCP))
const minuteurCodes = setInterval(() => { if (view.value === 'codes') charger() }, 5000)
onUnmounted(() => { clearInterval(minuteurCodes); mediaQuery?.removeEventListener?.('change', onMedia) })
watch(selectedPool, (p) => { if (p && p.id !== loadedPoolId) chargerPool().catch(() => {}) })
watch(view, (v) => { if (v === 'codes' || v === 'dashboard') charger() })

const nav = computed<{ id: View; label: string; sub: string; icon: string }[]>(() => [
  { id: 'dashboard', label: t('nav_dashboard'), sub: t('nav_dashboard_sub'), icon: 'M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z' },
  { id: 'pools', label: t('nav_pools'), sub: t('nav_pools_sub'), icon: 'M12 3l9 5-9 5-9-5 9-5zM3 13l9 5 9-5' },
  { id: 'users', label: t('nav_users'), sub: t('nav_users_sub'), icon: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8' },
  { id: 'groups', label: t('nav_groups'), sub: t('nav_groups_sub'), icon: 'M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM23 21v-2a4 4 0 0 0-3-3.9' },
  { id: 'codes', label: t('nav_codes'), sub: t('nav_codes_sub'), icon: 'M4 6h16v12H4zM4 7l8 6 8-6' },
  { id: 'testeur', label: t('nav_testeur'), sub: t('nav_testeur_sub'), icon: 'M9 3h6M10 3v6L4.5 19a2 2 0 0 0 1.8 3h11.4a2 2 0 0 0 1.8-3L14 9V3' },
  { id: 'avance', label: t('nav_avance'), sub: t('nav_avance_sub'), icon: 'M12 2l2.4 7.2H22l-6 4.4 2.3 7.4-6.3-4.6-6.3 4.6L8 13.6 2 9.2h7.6z' },
  { id: 'extensions', label: t('nav_extensions'), sub: t('nav_extensions_sub'), icon: 'M12 2v4M12 18v4M2 12h4M18 12h4M5 5l3 3M16 16l3 3M19 5l-3 3M8 16l-3 3' },
  { id: 'seed', label: t('nav_seed'), sub: t('nav_seed_sub'), icon: 'M12 22V10M12 10C12 6 9 3 5 3c0 4 3 7 7 7zM12 13c0-4 3-7 7-7 0 4-3 7-7 7z' },
  { id: 'reglages', label: t('nav_reglages'), sub: t('nav_reglages_sub'), icon: 'M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM19 12a7 7 0 0 0-.1-1.2l2-1.6-2-3.4-2.4 1a7 7 0 0 0-2-1.2L14 3h-4l-.5 2.6a7 7 0 0 0-2 1.2l-2.4-1-2 3.4 2 1.6A7 7 0 0 0 5 12c0 .4 0 .8.1 1.2l-2 1.6 2 3.4 2.4-1a7 7 0 0 0 2 1.2L10 21h4l.5-2.6a7 7 0 0 0 2-1.2l2.4 1 2-3.4-2-1.6c.1-.4.1-.8.1-1.2z' },
  { id: 'aide', label: t('nav_aide'), sub: t('nav_aide_sub'), icon: 'M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3M12 17h.01M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20z' },
])

// --- Recherche globale clavier (Ctrl+K) : pools, utilisateurs, groupes, écrans ---
const paletteOuverte = ref(false)
const paletteQuery = ref('')
const paletteIndex = ref(0)
const paletteInput = ref<HTMLInputElement | null>(null)
type ResultatPalette = { kind: string; label: string; sub: string; action: () => void }
const resultatsPalette = computed<ResultatPalette[]>(() => {
  const q = paletteQuery.value.trim().toLowerCase()
  const tout: ResultatPalette[] = [
    ...pools.value.map((pool) => ({
      kind: t('kind_pool'), label: pool.name, sub: pool.id,
      action: () => { selectedPool.value = pool; go('pools') },
    })),
    ...users.value.map((u) => ({
      kind: t('kind_user'), label: u.name || u.email, sub: u.email,
      action: () => { go('users'); openUser(u) },
    })),
    ...groups.value.map((g) => ({
      kind: t('kind_group'), label: g.name, sub: g.description || '',
      action: () => go('groups'),
    })),
    ...nav.value.map((n) => ({
      kind: t('kind_view'), label: n.label, sub: n.sub,
      action: () => go(n.id),
    })),
  ]
  return (q ? tout.filter((r) => (r.label + ' ' + r.sub).toLowerCase().includes(q)) : tout).slice(0, 12)
})
function ouvrirPalette() {
  paletteOuverte.value = true; paletteQuery.value = ''; paletteIndex.value = 0
  void nextTick(() => paletteInput.value?.focus())
}
function choisirPalette(r: ResultatPalette | undefined) {
  if (!r) return
  paletteOuverte.value = false
  r.action()
}
function touchePalette(e: KeyboardEvent) {
  if (e.key === 'ArrowDown') { e.preventDefault(); paletteIndex.value = Math.min(paletteIndex.value + 1, resultatsPalette.value.length - 1) }
  else if (e.key === 'ArrowUp') { e.preventDefault(); paletteIndex.value = Math.max(paletteIndex.value - 1, 0) }
  else if (e.key === 'Enter') choisirPalette(resultatsPalette.value[paletteIndex.value])
  else if (e.key === 'Escape') paletteOuverte.value = false
}
function toucheGlobale(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); ouvrirPalette() }
}
onMounted(() => window.addEventListener('keydown', toucheGlobale))
onUnmounted(() => window.removeEventListener('keydown', toucheGlobale))

const statusOptions = computed(() => [...new Set(users.value.map((u) => u.status))])
const codesAffiches = computed(() =>
  codesFilter.value ? codes.value.filter((c) => c.email === codesFilter.value) : codes.value,
)
const codesUtilisateur = (email: string) => codes.value.filter((c) => c.email === email && !c.used).length
function voirCodesUtilisateur(email: string) {
  codesFilter.value = email
  selectedUser.value = null
  go('codes')
}
const filteredUsers = computed(() =>
  users.value.filter(
    (u) =>
      (statusFilter.value === '__all__' || u.status === statusFilter.value) &&
      (groupFilter.value === '__all__' || u.groups.includes(groupFilter.value)) &&
      (u.name + u.email + u.username).toLowerCase().includes(search.value.toLowerCase()),
  ),
)

const envSnippet = computed(() =>
  selectedPool.value && clients.value.length
    ? `COGNITO_ENDPOINT=${vueEnsemble.value?.endpoint ?? 'http://localhost:9229'}
COGNITO_USER_POOL_ID=${selectedPool.value.id}
COGNITO_CLIENT_ID=${clients.value[0].id}`
    : t('no_pool_env'),
)
const jwksUrl = computed(() =>
  selectedPool.value
    ? `${vueEnsemble.value?.endpoint ?? 'http://localhost:9229'}/${selectedPool.value.id}/.well-known/jwks.json`
    : '',
)

let toastTimer: ReturnType<typeof setTimeout> | undefined
function notify(message: string) {
  toast.value = message
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (toast.value = ''), 3200)
}
async function copy(text: string, label: string) {
  try {
    await navigator.clipboard.writeText(text)
    notify(t('copied', { label }))
  } catch { notify(label) }
}
function download(filename: string, content: string, type: string) {
  const url = URL.createObjectURL(new Blob([content], { type }))
  const a = document.createElement('a')
  a.href = url; a.download = filename; a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

// --- Confirmation générique (actions destructives / sensibles) ---
const confirmState = ref<{
  title: string; message: string; confirmLabel: string; danger: boolean
  run: () => Promise<void>; error: string; busy: boolean
} | null>(null)
function askConfirm(title: string, message: string, confirmLabel: string, danger: boolean, run: () => Promise<void>) {
  confirmState.value = { title, message, confirmLabel, danger, run, error: '', busy: false }
}
async function runConfirm() {
  if (!confirmState.value) return
  confirmState.value.busy = true; confirmState.value.error = ''
  try {
    await confirmState.value.run()
    confirmState.value = null
  } catch (e) {
    if (confirmState.value) { confirmState.value.error = erreurMessage(e); confirmState.value.busy = false }
  }
}

// --- Pools ---
const poolForm = ref<any>(null)
function openCreatePool() {
  poolForm.value = {
    id: null, name: '', mfa: 'OPTIONAL', minimumLength: 8,
    requireUppercase: true, requireLowercase: true, requireNumbers: true, requireSymbols: false,
    error: '', busy: false,
  }
}
function openEditPool(pool: Pool) {
  poolForm.value = {
    id: pool.id, name: pool.name, mfa: pool.mfa,
    minimumLength: pool.policy?.minimumLength ?? 8,
    requireUppercase: pool.policy?.requireUppercase ?? true,
    requireLowercase: pool.policy?.requireLowercase ?? true,
    requireNumbers: pool.policy?.requireNumbers ?? true,
    requireSymbols: pool.policy?.requireSymbols ?? false,
    error: '', busy: false,
  }
}
async function submitPool() {
  const f = poolForm.value; f.busy = true; f.error = ''
  const body = {
    name: f.name.trim(), mfa: f.mfa, minimumLength: Number(f.minimumLength),
    requireUppercase: f.requireUppercase, requireLowercase: f.requireLowercase,
    requireNumbers: f.requireNumbers, requireSymbols: f.requireSymbols,
  }
  try {
    if (f.id) {
      await apiJson(`/_ui/api/pools/${encodeURIComponent(f.id)}`, 'PUT', body)
      notify(t('pool_saved'))
    } else {
      const res = await apiJson('/_ui/api/pools', 'POST', body)
      notify(t('pool_created'))
      poolForm.value = null
      await charger()
      const created = pools.value.find((p) => p.id === res.pool?.id)
      if (created) selectedPool.value = created
      return
    }
    poolForm.value = null
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false }
}
const deletePoolState = ref<any>(null)
async function submitDeletePool() {
  const s = deletePoolState.value; s.busy = true; s.error = ''
  try {
    await apiJson(`/_ui/api/pools/${encodeURIComponent(s.pool.id)}`, 'DELETE')
    if (selectedPool.value?.id === s.pool.id) { selectedPool.value = null; loadedPoolId = '' }
    deletePoolState.value = null
    notify(t('pool_deleted'))
    await charger()
  } catch (e) { s.error = erreurMessage(e); s.busy = false }
}

// --- Applications (clients) ---
const clientForm = ref<any>(null)
const secretOnce = ref<{ clientName: string; secret: string } | null>(null)
function openCreateClient() {
  clientForm.value = {
    id: null, name: '', generateSecret: false,
    flows: ['ALLOW_USER_PASSWORD_AUTH', 'ALLOW_REFRESH_TOKEN_AUTH'],
    accessTtlMin: 60, refreshTtlDays: 30, error: '', busy: false,
  }
}
function openEditClient(client: AppClient) {
  clientForm.value = {
    id: client.id, name: client.name, generateSecret: false,
    flows: [...(client.rawFlows ?? [])],
    accessTtlMin: client.accessTtlMin ?? 60, refreshTtlDays: client.refreshTtlDays ?? 30,
    error: '', busy: false,
  }
}
async function submitClient() {
  const f = clientForm.value; f.busy = true; f.error = ''
  try {
    if (f.id) {
      await apiJson(`${poolPath()}/clients/${encodeURIComponent(f.id)}`, 'PUT', {
        name: f.name.trim(), flows: f.flows,
        accessTtlMin: Number(f.accessTtlMin), refreshTtlDays: Number(f.refreshTtlDays),
      })
      notify(t('client_saved'))
    } else {
      const res = await apiJson(`${poolPath()}/clients`, 'POST', {
        name: f.name.trim(), generateSecret: f.generateSecret, flows: f.flows,
        accessTtlMin: Number(f.accessTtlMin), refreshTtlDays: Number(f.refreshTtlDays),
      })
      notify(t('client_created'))
      if (res.secret) secretOnce.value = { clientName: res.client?.name ?? f.name, secret: res.secret }
    }
    clientForm.value = null
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false }
}
function askDeleteClient(client: AppClient) {
  askConfirm(t('client_delete_title'), t('client_delete_warn', { name: client.name }), t('delete'), true, async () => {
    await apiJson(`${poolPath()}/clients/${encodeURIComponent(client.id)}`, 'DELETE')
    notify(t('client_deleted'))
    await charger()
  })
}

// --- Groupes ---
const groupForm = ref<any>(null)
function openCreateGroup() {
  groupForm.value = { originalName: null, name: '', description: '', precedence: 10, error: '', busy: false }
}
function openEditGroup(group: Group) {
  groupForm.value = {
    originalName: group.name, name: group.name, description: group.description,
    precedence: group.precedence, error: '', busy: false,
  }
}
async function submitGroup() {
  const f = groupForm.value; f.busy = true; f.error = ''
  try {
    if (f.originalName) {
      await apiJson(`${poolPath()}/groupes/${encodeURIComponent(f.originalName)}`, 'PUT', {
        description: f.description, precedence: Number(f.precedence),
      })
      notify(t('group_saved'))
    } else {
      await apiJson(`${poolPath()}/groupes`, 'POST', {
        name: f.name.trim(), description: f.description, precedence: Number(f.precedence),
      })
      notify(t('group_created'))
    }
    groupForm.value = null
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false }
}
function askDeleteGroup(group: Group) {
  askConfirm(t('group_delete_title'), t('group_delete_warn', { name: group.name }), t('delete'), true, async () => {
    await apiJson(`${poolPath()}/groupes/${encodeURIComponent(group.name)}`, 'DELETE')
    notify(t('group_deleted'))
    await charger()
  })
}
const membersForm = ref<any>(null)
function openMembers(group: Group) {
  membersForm.value = {
    group,
    selected: users.value.filter((u) => u.groups.includes(group.name)).map((u) => u.username || u.email),
    error: '', busy: false,
  }
}
async function submitMembers() {
  const f = membersForm.value; f.busy = true; f.error = ''
  try {
    for (const u of users.value) {
      const key = u.username || u.email
      const shouldBe = f.selected.includes(key)
      const is = u.groups.includes(f.group.name)
      if (shouldBe === is) continue
      const nextGroups = shouldBe
        ? [...u.groups, f.group.name]
        : u.groups.filter((g) => g !== f.group.name)
      await apiJson(`${poolPath()}/utilisateurs/${encodeURIComponent(key)}`, 'PUT', {
        name: u.name, email: u.email, groups: nextGroups,
      })
    }
    membersForm.value = null
    notify(t('members_saved'))
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false; await charger().catch(() => {}) }
}

// --- Utilisateurs ---
const userCreate = ref<any>(null)
function openCreateUser() {
  userCreate.value = { name: '', email: '', password: '', temporary: true, groups: [], error: '', busy: false }
}
async function submitCreateUser() {
  const f = userCreate.value; f.busy = true; f.error = ''
  try {
    await apiJson(`${poolPath()}/utilisateurs`, 'POST', {
      email: f.email.trim(), name: f.name.trim(), password: f.password,
      temporary: f.temporary, groups: f.groups,
    })
    userCreate.value = null
    notify(t('user_created'))
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false }
}
const editUser = ref<any>({ name: '', email: '', groups: [], error: '', busy: false })
function syncEditUser(u: User) {
  editUser.value = { name: u.name, email: u.email, groups: [...u.groups], error: '', busy: false }
}
function openUser(u: User) { selectedUser.value = u; syncEditUser(u) }
const userKey = (u: User) => u.username || u.email
async function submitEditUser() {
  if (!selectedUser.value) return
  const f = editUser.value; f.busy = true; f.error = ''
  try {
    await apiJson(`${poolPath()}/utilisateurs/${encodeURIComponent(userKey(selectedUser.value))}`, 'PUT', {
      name: f.name.trim(), email: f.email.trim(), groups: f.groups,
    })
    notify(t('user_saved'))
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false }
}
function userAction(action: string, extra?: Record<string, unknown>) {
  return apiJson(
    `${poolPath()}/utilisateurs/${encodeURIComponent(userKey(selectedUser.value!))}/action`,
    'POST', { action, ...extra },
  )
}
function askUserAction(action: string, messageKey: string, labelKey: string, danger: boolean) {
  const u = selectedUser.value!
  askConfirm(t('confirm_action_title'), t(messageKey, { email: u.email }), t(labelKey), danger, async () => {
    await userAction(action)
    notify(action === 'delete' ? t('user_deleted') : t('action_done'))
    if (action === 'delete') selectedUser.value = null
    await charger()
  })
}
const setPasswordForm = ref<any>(null)
async function submitSetPassword() {
  const f = setPasswordForm.value; f.busy = true; f.error = ''
  try {
    await userAction('setPassword', { password: f.password, permanent: f.permanent })
    setPasswordForm.value = null
    notify(t('password_set'))
    await charger()
  } catch (e) { f.error = erreurMessage(e); f.busy = false }
}
function exportCsv() {
  const esc = (v: string) => `"${String(v ?? '').replaceAll('"', '""')}"`
  const header = ['name', 'email', 'username', 'sub', 'status', 'rawStatus', 'groups', 'mfa', 'created', 'lastLogin']
  const lines = filteredUsers.value.map((u) =>
    [u.name, u.email, u.username, u.sub, u.status, u.rawStatus, u.groups.join(' '), u.mfa ? 'TOTP' : '', u.created, u.lastLogin]
      .map(esc).join(','),
  )
  download('utilisateurs.csv', '﻿' + [header.join(','), ...lines].join('\n'), 'text/csv;charset=utf-8')
  notify(t('csv_exported', { n: filteredUsers.value.length }))
}

// --- Seed / réglages ---
const seedExport = ref('')
const seedError = ref('')
const seedBusy = ref(false)
async function exportSeed() {
  seedBusy.value = true; seedError.value = ''
  try {
    const res = await api('/_ui/api/seed/export')
    seedExport.value = res.yaml ?? ''
    notify(t('seed_exported'))
  } catch (e) { seedError.value = erreurMessage(e) } finally { seedBusy.value = false }
}
const resetState = ref<any>(null)
async function submitReset() {
  const s = resetState.value; s.busy = true; s.error = ''
  try {
    await apiJson('/_ui/api/reset', 'POST', { confirmation: s.input })
    resetState.value = null
    selectedPool.value = null; loadedPoolId = ''; selectedUser.value = null; seedExport.value = ''
    notify(t('reset_done'))
    await charger()
  } catch (e) { s.error = erreurMessage(e); s.busy = false }
}

// --- Testeur ---
function decoderJwt(token: string): Record<string, any> {
  try {
    const partie = token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')
    return JSON.parse(atob(partie.padEnd(Math.ceil(partie.length / 4) * 4, '=')))
  } catch { return {} }
}
const claims = computed<[string, string][]>(() => {
  if (!testJetons.value) return [['sub', '—'], ['cognito:groups', t('claims_placeholder')]]
  const c = decoderJwt(testJetons.value.idToken)
  return Object.entries(c).map(([k, v]) => [k, Array.isArray(v) ? v.join(', ') : String(v)])
})
const avance = ref<any>(null)
const avanceError = ref('')
const attrForm = ref({ name: '', dataType: 'String', mutable: true })
const tagsTexte = ref('')
const importCsv = ref('cognito:username,email\nlea,lea@exemple.fr\n')
const importResultat = ref<any>(null)
const devicesUser = ref('')
const devices = ref<any[]>([])
const domaineForm = ref('')
const rsForm = ref({ identifier: '', name: '', scopes: '' })
const idpForm = ref({ name: '', type: 'OIDC' })
async function chargerAvance() {
  if (!selectedPool.value) return
  try {
    avance.value = await api(`${poolPath()}/avance`)
    tagsTexte.value = Object.entries(avance.value.tags ?? {}).map(([k, v]) => `${k}=${v}`).join('\n')
    avanceError.value = ''
  } catch (e: any) { avanceError.value = erreurMessage(e) }
}
watch(view, (v) => { if (v === 'avance') chargerAvance() })
watch(selectedPool, () => { if (view.value === 'avance') chargerAvance() })
async function avanceAction(run: () => Promise<any>, message?: string) {
  try { await run(); await chargerAvance(); if (message) notify(message) }
  catch (e: any) { avanceError.value = erreurMessage(e) }
}
const ajouterAttribut = () => avanceAction(() => apiJson(`${poolPath()}/attributs-custom`, 'POST', attrForm.value), t('avance_saved'))
const sauverTags = () => avanceAction(() => {
  const tags: Record<string, string> = {}
  for (const ligne of tagsTexte.value.split('\n')) {
    const i = ligne.indexOf('=')
    if (i > 0) tags[ligne.slice(0, i).trim()] = ligne.slice(i + 1).trim()
  }
  return apiJson(`${poolPath()}/tags`, 'PUT', { tags })
}, t('avance_saved'))
async function lancerImport() {
  try {
    const res = await apiJson(`${poolPath()}/import`, 'POST', { name: 'import-ihm', csv: importCsv.value })
    importResultat.value = res.job
    notify(t('avance_import_done', { n: res.job.ImportedUsers ?? 0 }))
    await chargerAvance(); await charger()
  } catch (e: any) { avanceError.value = erreurMessage(e) }
}
async function chargerAppareils() {
  try {
    const res = await api(`${poolPath()}/utilisateurs/${encodeURIComponent(devicesUser.value)}/appareils`)
    devices.value = res.appareils; avanceError.value = ''
  } catch (e: any) { avanceError.value = erreurMessage(e); devices.value = [] }
}
async function oublierAppareil(deviceKey: string) {
  await avanceAction(() => apiJson(
    `${poolPath()}/utilisateurs/${encodeURIComponent(devicesUser.value)}/appareils/${encodeURIComponent(deviceKey)}`, 'DELETE'))
  await chargerAppareils()
}
const creerDomaine = () => avanceAction(() => apiJson(`${poolPath()}/domaines`, 'POST', { domain: domaineForm.value }), t('avance_saved'))
const creerRS = () => avanceAction(() => apiJson(`${poolPath()}/resource-servers`, 'POST', rsForm.value), t('avance_saved'))
const creerIdP = () => avanceAction(() => apiJson(`${poolPath()}/identity-providers`, 'POST', idpForm.value), t('avance_saved'))
const extensions = ref<any>(null)
const extensionsError = ref('')
const webhooksTexte = ref('')
const identityPoolForm = ref({ name: '', allowUnauthenticated: true })
async function chargerExtensions() {
  if (!selectedPool.value) return
  try {
    extensions.value = await api(`${poolPath()}/extensions`)
    webhooksTexte.value = Object.entries(extensions.value.webhooks ?? {}).map(([k, v]) => `${k}=${v}`).join('\n')
    extensionsError.value = ''
  } catch (e: any) { extensionsError.value = erreurMessage(e) }
}
watch(view, (v) => { if (v === 'extensions') chargerExtensions() })
watch(selectedPool, () => { if (view.value === 'extensions') chargerExtensions() })
async function extensionsAction(run: () => Promise<any>) {
  try { await run(); await chargerExtensions(); notify(t('avance_saved')) }
  catch (e: any) { extensionsError.value = erreurMessage(e) }
}
const sauverWebhooks = () => extensionsAction(() => {
  const webhooks: Record<string, string> = {}
  for (const ligne of webhooksTexte.value.split('\n')) {
    const i = ligne.indexOf('=')
    if (i > 0) webhooks[ligne.slice(0, i).trim()] = ligne.slice(i + 1).trim()
  }
  return apiJson(`${poolPath()}/webhooks`, 'PUT', { webhooks })
})
const creerIdentityPool = () => extensionsAction(() => apiJson('/_ui/api/identity-pools', 'POST', identityPoolForm.value))
const supprimerIdentityPool = (id: string) => extensionsAction(() => apiJson(`/_ui/api/identity-pools/${encodeURIComponent(id)}`, 'DELETE'))

async function testLogin() {
  testError.value = ''
  testEnrole.value = false
  if (!testClientId.value) { testError.value = t('no_client'); return }
  try {
    const res = await apiJson('/_ui/api/testeur/connexion', 'POST', {
      clientId: testClientId.value, email: testEmail.value, password: testPassword.value,
    })
    if (res.challenge === 'SOFTWARE_TOKEN_MFA' || res.challenge === 'SMS_MFA') {
      testChallenge.value = res.challenge; testSession.value = res.session; testStep.value = 'mfa'
    } else if (res.challenge === 'MFA_SETUP') {
      await demarrerEnrolement({ session: res.session })
    } else if (res.challenge) {
      testError.value = t('new_password_note')
    } else {
      testJetons.value = res.jetons; testStep.value = 'tokens'
    }
  } catch (e: any) {
    testError.value = `${e?.erreur ?? t('login_refused')}${e?.type ? ` (${e.type})` : ''}`
  }
}
async function testMfa() {
  testError.value = ''
  try {
    const res = await apiJson('/_ui/api/testeur/challenge', 'POST', {
      clientId: testClientId.value, email: testEmail.value,
      session: testSession.value, code: testCode.value, challenge: testChallenge.value,
    })
    if (res.challenge === 'SOFTWARE_TOKEN_MFA') { testSession.value = res.session; testChallenge.value = res.challenge }
    else if (res.challenge) { testError.value = t('new_password_note'); testStep.value = 'login' }
    else { testJetons.value = res.jetons; testStep.value = 'tokens' }
  } catch (e: any) {
    testError.value = `${e?.erreur ?? t('code_refused')}${e?.type ? ` (${e.type})` : ''}`
  }
}
// Enrôlement TOTP : session MFA_SETUP (MFA obligatoire) ou access
// token (volontaire, MFA optionnel, après une connexion réussie).
async function demarrerEnrolement(identite: { session?: string; accessToken?: string }) {
  testError.value = ''
  testCode.value = ''
  try {
    const res = await apiJson('/_ui/api/testeur/enrolement', 'POST', identite)
    testSecret.value = res.secret
    testSession.value = res.session ?? ''
    testEnrolementVolontaire.value = !!identite.accessToken
    testStep.value = 'enrolement'
  } catch (e: any) {
    testError.value = `${e?.erreur ?? t('code_refused')}${e?.type ? ` (${e.type})` : ''}`
  }
}
async function validerEnrolement() {
  testError.value = ''
  try {
    const res = await apiJson('/_ui/api/testeur/enrolement/valider', 'POST', {
      clientId: testClientId.value, email: testEmail.value, code: testCode.value,
      ...(testEnrolementVolontaire.value
        ? { accessToken: testJetons.value?.accessToken }
        : { session: testSession.value }),
    })
    testSecret.value = ''
    testCode.value = ''
    testEnrole.value = true
    if (res.jetons) testJetons.value = res.jetons
    testStep.value = 'tokens'
    chargerPool().catch(() => {})
  } catch (e: any) {
    // Code faux : le secret et la session restent valables, on réessaie.
    testError.value = `${t('enrolement_code_refuse')}${e?.type ? ` (${e.type})` : ''}`
  }
}
</script>

<template>
  <div class="app" :class="{ dark }">
    <aside class="sidebar">
      <div class="brand">
        <div class="logo" role="img" aria-label="Logo Gognito"></div>
        <div><strong>Gognito</strong><span>Console locale</span></div>
      </div>
      <nav>
        <button v-for="item in nav" :key="item.id" :class="{ active: view === item.id }" @click="go(item.id)">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path :d="item.icon" /></svg>
          <span><b>{{ item.label }}</b><small>{{ item.sub }}</small></span>
          <em v-if="item.id === 'codes' && codes.length">{{ codes.length }}</em>
        </button>
      </nav>
      <div class="sidebar-foot">
        <div class="local-badge">{{ t('local_only') }}</div>
        <p>{{ t('local_only_desc') }}</p>
        <div class="row">
          <label class="side-select">{{ t('theme') }}
            <select v-model="themeMode">
              <option value="system">{{ t('theme_system') }}</option>
              <option value="light">{{ t('theme_light') }}</option>
              <option value="dark">{{ t('theme_dark') }}</option>
            </select>
          </label>
          <label class="side-select">{{ t('language') }}
            <select v-model="lang"><option value="fr">Français</option><option value="en">English</option></select>
          </label>
        </div>
      </div>
    </aside>

    <main>
      <p v-if="chargement && !vueEnsemble" class="card">{{ t('loading') }}</p>
      <p v-else-if="erreurApi" class="card error">{{ erreurApi }} <button class="link" @click="charger">{{ t('retry') }}</button></p>
      <div v-else-if="!pools.length" class="card row between">
        <span>{{ t('no_pool') }}</span>
        <button class="primary" @click="openCreatePool">{{ t('new_pool') }}</button>
      </div>
      <header class="topbar">
        <div>
          <h1>{{ t('title_' + view) }}</h1>
          <p>{{ t('desc_' + view) }}</p>
        </div>
        <button class="secondary" @click="ouvrirPalette">{{ t('search_global') }} <kbd>{{ t('search_hint') }}</kbd></button>
        <div class="pool-picker">
          <label>{{ t('active_directory') }}</label>
          <select v-model="selectedPool" :disabled="!pools.length">
            <option v-for="pool in pools" :key="pool.id" :value="pool">{{ pool.name }}</option>
          </select>
        </div>
      </header>

      <!-- Vue d'ensemble -->
      <section v-if="view === 'dashboard'" class="stack">
        <div class="grid stats">
          <article class="card stat"><span>{{ t('service') }}</span><strong class="ok">{{ t('online') }}</strong><small>{{ vueEnsemble?.endpoint }} · v{{ vueEnsemble?.version }}</small></article>
          <article class="card stat"><span>{{ t('user_pools_stat') }}</span><strong>{{ pools.length }}</strong><small>{{ pools.map((p) => p.name).join(' · ') }}</small></article>
          <article class="card stat"><span>{{ t('users_active') }}</span><strong>{{ selectedPool?.users ?? 0 }}</strong><small>{{ t('to_confirm_n', { n: users.filter((u) => u.rawStatus === 'UNCONFIRMED' || u.status === 'À confirmer').length }) }}</small></article>
          <article class="card stat"><span>{{ t('pending_codes') }}</span><strong>{{ codes.length }}</strong><small><button class="link" @click="codesFilter = ''; go('codes')">{{ t('see_codes') }}</button></small></article>
        </div>
        <div class="grid two">
          <article class="card">
            <h2>{{ t('connect_app') }}</h2>
            <p class="muted">{{ t('connect_app_desc') }}</p>
            <pre>{{ envSnippet }}</pre>
            <button class="primary" @click="copy(envSnippet, t('configuration'))">{{ t('copy_config') }}</button>
          </article>
          <article class="card">
            <h2>{{ t('start_title') }}</h2>
            <ol class="steps"><li>{{ t('step1') }}</li><li>{{ t('step2') }}</li><li>{{ t('step3') }}</li></ol>
            <button class="secondary" @click="go('testeur')">{{ t('open_tester') }}</button>
          </article>
        </div>
        <article class="card">
          <h2>{{ t('recent_activity') }}</h2>
          <ul class="activity">
            <li v-for="(a, i) in (vueEnsemble?.activite ?? [])" :key="i"><span class="dot ok"></span> {{ a.message }} <small>{{ new Date(a.quand).toLocaleTimeString(lang === 'fr' ? 'fr-FR' : 'en-GB') }}</small></li>
            <li v-if="!(vueEnsemble?.activite?.length)"><span class="dot"></span> {{ t('no_activity') }} <small>{{ t('no_activity_sub') }}</small></li>
          </ul>
        </article>
      </section>

      <!-- Pools + applications -->
      <section v-if="view === 'pools'" class="stack">
        <div class="row end"><button class="primary" @click="openCreatePool">{{ t('new_pool') }}</button></div>
        <p v-if="!pools.length && !chargement" class="card empty">{{ t('empty_pools') }}</p>
        <div class="grid two">
          <article v-for="pool in pools" :key="pool.id" class="card pool" :class="{ selected: selectedPool?.id === pool.id }">
            <div class="row between"><h2>{{ pool.name }}</h2><span class="pill">{{ pool.region }}</span></div>
            <p class="mono muted">{{ pool.id }}</p>
            <dl>
              <div><dt>{{ t('users_label') }}</dt><dd>{{ pool.users }}</dd></div>
              <div><dt>{{ t('applications') }}</dt><dd>{{ pool.clients }}</dd></div>
              <div><dt>{{ t('groups_label') }}</dt><dd>{{ pool.groups }}</dd></div>
              <div><dt>{{ t('mfa') }}</dt><dd>{{ mfaLabel(pool.mfa) }}</dd></div>
            </dl>
            <p class="muted">{{ t('password_policy') }} : {{ pool.passwordPolicy }}</p>
            <div class="row">
              <button v-if="selectedPool?.id !== pool.id" class="secondary" @click="selectedPool = pool; notify(t('pool_activated', { name: pool.name }))">{{ t('activate') }}</button>
              <span v-else class="pill">{{ t('active') }}</span>
              <button class="ghost" @click="copy(pool.id, t('pool_id'))">{{ t('copy_id') }}</button>
              <button class="ghost" @click="openEditPool(pool)">{{ t('edit') }}</button>
              <button class="danger" @click="deletePoolState = { pool, input: '', error: '', busy: false }">{{ t('delete') }}</button>
            </div>
          </article>
        </div>

        <article v-if="selectedPool" class="card">
          <div class="row between">
            <h2>{{ t('clients_title') }} <small class="muted">(app clients)</small></h2>
            <button class="primary" @click="openCreateClient">{{ t('new_client') }}</button>
          </div>
          <p class="muted">{{ t('clients_desc') }}</p>
          <div class="table-wrap"><table>
            <thead><tr><th>{{ t('client_col') }}</th><th>{{ t('id_col') }}</th><th>{{ t('secret_col') }}</th><th>{{ t('flows_col') }}</th><th>{{ t('durations_col') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="client in clients" :key="client.id">
                <td><b>{{ client.name }}</b></td>
                <td class="mono">{{ client.id.slice(0, 18) }}… <button class="link" @click="copy(client.id, 'Client ID')">{{ t('copy') }}</button></td>
                <td>{{ client.hasSecret ? t('secret_yes_once') : t('secret_no') }}</td>
                <td>{{ client.rawFlows?.length ? client.rawFlows.map(flowLabel).join(' · ') : client.flows.join(' · ') }}</td>
                <td>{{ client.tokenValidity }}</td>
                <td><div class="row">
                  <button class="secondary small" @click="openEditClient(client)">{{ t('edit') }}</button>
                  <button class="danger small" @click="askDeleteClient(client)">{{ t('delete') }}</button>
                </div></td>
              </tr>
              <tr v-if="!clients.length"><td colspan="6" class="empty">{{ t('no_clients') }}</td></tr>
            </tbody>
          </table></div>
          <p v-if="jwksUrl" class="muted">{{ t('jwks_url') }} : <span class="mono">{{ jwksUrl }}</span>
            <button class="link" @click="copy(jwksUrl, t('jwks_url'))">{{ t('copy') }}</button></p>
        </article>
      </section>

      <!-- Utilisateurs -->
      <section v-if="view === 'users'" class="stack">
        <p v-if="!selectedPool" class="card">{{ t('need_pool') }}</p>
        <template v-else>
          <div class="toolbar card">
            <input v-model="search" type="search" :placeholder="t('search_ph')" />
            <select v-model="statusFilter">
              <option value="__all__">{{ t('all_statuses') }}</option>
              <option v-for="s in statusOptions" :key="s" :value="s">{{ s }}</option>
            </select>
            <select v-model="groupFilter">
              <option value="__all__">{{ t('all_groups') }}</option>
              <option v-for="g in groups" :key="g.name" :value="g.name">{{ g.name }}</option>
            </select>
            <button class="secondary" @click="exportCsv">{{ t('export_csv') }}</button>
            <button class="primary" @click="openCreateUser">{{ t('create_user') }}</button>
          </div>
          <article class="card">
            <div class="table-wrap"><table>
              <thead><tr><th>{{ t('user_col') }}</th><th>{{ t('status_col') }}</th><th>{{ t('groups_label') }}</th><th>{{ t('mfa_col') }}</th><th>{{ t('last_login') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="user in filteredUsers" :key="user.sub">
                  <td><b>{{ user.name }}</b><br /><span class="muted">{{ user.email }}</span></td>
                  <td><span class="pill" :data-status="user.status">{{ user.status }}</span></td>
                  <td><span v-for="g in user.groups" :key="g" class="pill soft">{{ g }}</span><span v-if="!user.groups?.length" class="muted">—</span></td>
                  <td>{{ user.mfa ? t('totp_active') : t('no_mfa') }}</td>
                  <td>{{ user.lastLogin }}</td>
                  <td><button class="secondary small" @click="openUser(user)">{{ t('open') }}</button></td>
                </tr>
                <tr v-if="!filteredUsers.length"><td colspan="6" class="empty">{{ t('no_users_match') }}</td></tr>
              </tbody>
            </table></div>
          </article>
        </template>
      </section>

      <!-- Groupes -->
      <section v-if="view === 'groups'" class="stack">
        <p v-if="!selectedPool" class="card">{{ t('need_pool') }}</p>
        <template v-else>
          <div class="row end"><button class="primary" @click="openCreateGroup">{{ t('new_group') }}</button></div>
          <div class="grid three">
            <article v-for="group in groups" :key="group.name" class="card">
              <div class="row between"><h2 class="mono">{{ group.name }}</h2><span class="pill soft">{{ t('members_n', { n: group.members }) }}</span></div>
              <p>{{ group.description }}</p>
              <p class="muted">{{ t('precedence') }} {{ group.precedence }} · {{ t('appears_in') }} <span class="mono">cognito:groups</span></p>
              <div class="row">
                <button class="secondary small" @click="openMembers(group)">{{ t('manage_members') }}</button>
                <button class="ghost small" @click="openEditGroup(group)">{{ t('edit') }}</button>
                <button class="danger small" @click="askDeleteGroup(group)">{{ t('delete') }}</button>
              </div>
            </article>
            <article v-if="!groups.length" class="card"><p class="muted">{{ t('no_groups') }}</p></article>
          </div>
          <article class="card hint">
            <h2>{{ t('group_help_title') }}</h2>
            <p>{{ t('group_help_desc') }}</p>
            <p class="muted">{{ t('precedence_help') }}</p>
          </article>
        </template>
      </section>

      <!-- Codes -->
      <section v-if="view === 'codes'" class="stack">
        <article class="card">
          <p v-if="codesFilter" class="row"><span class="pill">{{ t('codes_filtered', { email: codesFilter }) }}</span>
            <button class="link" @click="codesFilter = ''">{{ t('clear_filter') }}</button></p>
          <div class="row between"><h2>{{ t('local_box') }}</h2><button class="secondary small" @click="charger">{{ t('refresh') }}</button></div>
          <p class="muted">{{ t('codes_desc') }}</p>
          <div class="table-wrap"><table>
            <thead><tr><th>{{ t('type_col') }}</th><th>{{ t('for_col') }}</th><th>{{ t('code_col') }}</th><th>{{ t('expires_col') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="code in codesAffiches" :key="code.id" :class="{ used: code.used }">
                <td>{{ code.kind }}<span v-if="code.used" class="pill soft">{{ t('used') }}</span></td><td>{{ code.email }}</td>
                <td class="code">{{ code.code }}</td><td>{{ code.expires }}</td>
                <td><button class="secondary small" :disabled="code.used" @click="copy(code.code, t('code_col'))">{{ t('copy') }}</button></td>
              </tr>
              <tr v-if="!codesAffiches.length"><td colspan="5" class="empty">{{ codesFilter ? t('no_codes_user') : t('no_codes') }}</td></tr>
            </tbody>
          </table></div>
        </article>
      </section>

      <!-- Testeur -->
      <section v-if="view === 'testeur'" class="grid two">
        <article class="card">
          <h2>{{ testStep === 'login' ? t('login_title') : testStep === 'mfa' ? t('mfa_title') : testStep === 'enrolement' ? t('enrolement_title') : t('login_success') }}</h2>
          <template v-if="testStep === 'login'">
            <p class="muted">{{ t('tester_help') }}</p>
            <label>{{ t('client_label') }}
              <select v-model="testClientId">
                <option v-for="client in clients" :key="client.id" :value="client.id">{{ client.name }} ({{ client.id.slice(0, 12) }}…)</option>
              </select>
            </label>
            <p v-if="!clients.length" class="error">{{ t('no_client') }}</p>
            <label>{{ t('email') }}<input v-model="testEmail" type="email" /></label>
            <label>{{ t('password') }}<input v-model="testPassword" type="password" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <button class="primary" @click="testLogin">{{ t('sign_in') }}</button>
          </template>
          <template v-else-if="testStep === 'mfa'">
            <p class="muted">{{ t('mfa_challenge_help') }}</p>
            <label>{{ t('code_6') }}<input v-model="testCode" inputmode="numeric" maxlength="6" placeholder="123456" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <div class="row"><button class="primary" @click="testMfa">{{ t('validate') }}</button><button class="ghost" @click="testStep = 'login'">{{ t('restart') }}</button></div>
          </template>
          <template v-else-if="testStep === 'enrolement'">
            <p class="muted">{{ testEnrolementVolontaire ? t('enrolement_volontaire_help') : t('enrolement_help') }}</p>
            <div class="qr-enrolement" v-html="testQrSvg"></div>
            <p class="muted">{{ t('enrolement_secret') }}</p>
            <p class="mono secret-enrolement">{{ testSecret }}</p>
            <div class="row">
              <button class="secondary small" @click="copy(testSecret, t('enrolement_copier_secret'))">{{ t('enrolement_copier_secret') }}</button>
              <button class="secondary small" @click="copy(testOtpauth, t('enrolement_copier_lien'))">{{ t('enrolement_copier_lien') }}</button>
            </div>
            <label>{{ t('code_6') }}<input v-model="testCode" inputmode="numeric" maxlength="6" placeholder="123456" /></label>
            <p v-if="testError" class="error">{{ testError }}</p>
            <div class="row"><button class="primary" @click="validerEnrolement">{{ t('enrolement_valider') }}</button><button class="ghost" @click="testStep = 'login'; testSecret = ''">{{ t('restart') }}</button></div>
          </template>
          <template v-else>
            <p class="ok-text">{{ t('tokens_issued') }}</p>
            <p v-if="testEnrole" class="ok-text">{{ t('enrolement_fait') }}</p>
            <p v-if="testPeutEnroler"><button class="secondary" @click="demarrerEnrolement({ accessToken: testJetons?.accessToken })">{{ t('enrolement_activer') }}</button></p>
            <p v-if="testError" class="error">{{ testError }}</p>
            <p class="mono muted">JWKS : {{ jwksUrl }}</p>
            <button class="secondary" @click="testStep = 'login'; testCode = ''">{{ t('redo_test') }}</button>
          </template>
        </article>
        <article class="card">
          <h2>{{ t('claims_title') }}</h2>
          <p class="muted">{{ t('claims_desc') }}</p>
          <dl class="claims">
            <div v-for="[key, value] in claims" :key="key"><dt class="mono">{{ key }}</dt><dd>{{ value }}</dd></div>
          </dl>
          <pre class="jwt">{{ testJetons?.idToken ?? t('id_token_placeholder') }}</pre>
        </article>
      </section>

      <!-- Seed -->
      <section v-if="view === 'seed'" class="grid two">
        <article class="card">
          <h2>{{ t('seed_applied') }}</h2>
          <p class="muted">{{ t('seed_desc') }}</p>
          <dl class="claims">
            <div><dt>{{ t('seed_state') }}</dt><dd class="mono">{{ vueEnsemble?.seed || t('seed_none') }}</dd></div>
            <div><dt>{{ t('database') }}</dt><dd class="mono">{{ vueEnsemble?.db }}</dd></div>
          </dl>
          <p class="muted">{{ t('seed_export_help') }}</p>
          <p v-if="seedError" class="error">{{ seedError }}</p>
          <div class="row">
            <button class="primary" :disabled="seedBusy" @click="exportSeed">{{ seedBusy ? t('saving') : t('export_seed') }}</button>
            <button v-if="seedExport" class="secondary" @click="download('gognito-seed.yaml', seedExport, 'text/yaml;charset=utf-8')">{{ t('download_yaml') }}</button>
            <button v-if="seedExport" class="ghost" @click="copy(seedExport, 'Seed YAML')">{{ t('copy_yaml') }}</button>
          </div>
          <pre v-if="seedExport" class="seed-export">{{ seedExport }}</pre>
        </article>
        <article class="card">
          <h2>{{ t('applied_state') }}</h2>
          <ul class="activity">
            <li v-for="pool in pools" :key="pool.id"><span class="dot ok"></span> {{ pool.name }} <small class="mono">{{ pool.id }}</small></li>
            <li><span class="dot ok"></span> {{ t('pools_users_groups', { pools: vueEnsemble?.pools ?? pools.length, users: vueEnsemble?.utilisateurs ?? 0, groups: vueEnsemble?.groupes ?? 0 }) }} <small>{{ t('real_db_state') }}</small></li>
          </ul>
        </article>
      </section>

      <!-- Réglages -->
      <section v-if="view === 'reglages'" class="stack">
        <article class="card">
          <h2>{{ t('code_delivery') }}</h2>
          <label class="check"><input type="checkbox" checked disabled /> {{ t('logs_always') }}</label>
          <label class="check"><input type="checkbox" disabled :checked="(vueEnsemble?.codeDelivery ?? '').includes('smtp') || (vueEnsemble?.codeDelivery ?? '').includes('mailpit')" /> {{ t('mailpit_label') }} <small class="muted">(COGNITO_LOCAL_CODE_DELIVERY = {{ vueEnsemble?.codeDelivery }})</small></label>
          <label class="check"><input type="checkbox" disabled :checked="vueEnsemble?.devCodes" /> {{ t('dev_endpoint_label') }} <span class="pill warn">{{ t('disabled_default') }}</span></label>
        </article>
        <article class="card">
          <h2>{{ t('local_data') }}</h2>
          <dl class="claims">
            <div><dt>{{ t('endpoint_label') }}</dt><dd class="mono">{{ vueEnsemble?.endpoint }}</dd></div>
            <div><dt>{{ t('version_label') }}</dt><dd>{{ vueEnsemble?.version }}</dd></div>
            <div><dt>{{ t('database') }}</dt><dd class="mono">{{ vueEnsemble?.db }}</dd></div>
            <div><dt>{{ t('seed_label') }}</dt><dd class="mono">{{ vueEnsemble?.seed || t('seed_none') }}</dd></div>
          </dl>
        </article>
        <article class="card danger-zone">
          <h2>{{ t('reset_title') }}</h2>
          <p class="muted">{{ t('reset_desc') }}</p>
          <button class="danger" @click="resetState = { input: '', error: '', busy: false }">{{ t('reset_button') }}</button>
        </article>
        <article class="card hint"><h2>{{ t('reminder_title') }}</h2><p>{{ t('reminder_desc') }}</p></article>
      </section>

      <!-- Fidélité étendue (phase 3) -->
      <section v-if="view === 'avance'" class="stack">
        <p v-if="avanceError" class="card error">{{ avanceError }}</p>
        <p class="card hint">{{ t('avance_sms_note') }}</p>
        <div class="grid two">
          <article class="card">
            <h2>{{ t('avance_custom') }}</h2>
            <p class="muted">{{ t('avance_custom_desc') }}</p>
            <ul v-if="avance?.customAttributes?.length">
              <li v-for="a in avance.customAttributes" :key="a.name" class="mono">custom:{{ a.name }} · {{ a.dataType }} · {{ a.mutable ? 'mutable' : 'immutable' }}</li>
            </ul>
            <p v-else class="muted">{{ t('avance_no_custom') }}</p>
            <label>{{ t('avance_attr_name') }}<input v-model="attrForm.name" placeholder="equipe" /></label>
            <label>{{ t('avance_attr_type') }}
              <select v-model="attrForm.dataType"><option>String</option><option>Number</option><option>Boolean</option><option>DateTime</option></select>
            </label>
            <label class="check"><input type="checkbox" v-model="attrForm.mutable" /> {{ t('avance_mutable') }}</label>
            <button class="primary" @click="ajouterAttribut">{{ t('avance_add_attr') }}</button>
          </article>
          <article class="card">
            <h2>{{ t('avance_tags') }}</h2>
            <p class="muted">{{ t('avance_tags_desc') }} <span class="mono">{{ avance?.arn }}</span></p>
            <label><textarea v-model="tagsTexte" rows="4" placeholder="env=local"></textarea></label>
            <button class="primary" @click="sauverTags">{{ t('avance_save_tags') }}</button>
          </article>
        </div>
        <div class="grid two">
          <article class="card">
            <h2>{{ t('avance_import') }}</h2>
            <p class="muted">{{ t('avance_import_desc') }}</p>
            <p class="mono muted">{{ (avance?.csvHeader ?? []).join(',') }}</p>
            <label><textarea v-model="importCsv" rows="6"></textarea></label>
            <button class="primary" @click="lancerImport">{{ t('avance_import_run') }}</button>
            <div v-if="importResultat">
              <p><b>{{ importResultat.Status }}</b> · {{ importResultat.ImportedUsers }} importé(s) · {{ importResultat.SkippedUsers }} ignoré(s) · {{ importResultat.FailedUsers }} échec(s)</p>
              <ul v-if="importResultat.ErreursLocales?.length"><li v-for="e in importResultat.ErreursLocales" :key="e">{{ e }}</li></ul>
            </div>
            <h3>{{ t('avance_jobs') }}</h3>
            <ul><li v-for="j in avance?.jobs ?? []" :key="j.JobId" class="mono">{{ j.JobName }} · {{ j.Status }} · {{ j.ImportedUsers }}/{{ j.FailedUsers }}</li></ul>
          </article>
          <article class="card">
            <h2>{{ t('avance_devices') }}</h2>
            <p class="muted">{{ t('avance_devices_desc') }}</p>
            <label>{{ t('username_label') }}<input v-model="devicesUser" placeholder="lea" /></label>
            <button class="secondary" @click="chargerAppareils">{{ t('avance_devices_load') }}</button>
            <ul v-if="devices.length">
              <li v-for="d in devices" :key="d.DeviceKey">
                <span class="mono">{{ d.DeviceName || d.DeviceKey }}</span> · {{ d.DeviceRememberedStatus }}
                <button class="link" @click="oublierAppareil(d.DeviceKey)">{{ t('avance_forget') }}</button>
              </li>
            </ul>
            <p v-else class="muted">{{ t('avance_no_devices') }}</p>
          </article>
        </div>
        <article class="card">
          <h2>{{ t('avance_resources') }}</h2>
          <div class="grid two">
            <div>
              <label>{{ t('avance_domain') }}<input v-model="domaineForm" placeholder="mon-app" /></label>
              <button class="secondary" @click="creerDomaine">{{ t('create') }}</button>
              <ul><li v-for="d in avance?.domaines ?? []" :key="d.Domain" class="mono">{{ d.Domain }} · {{ d.Status }}</li></ul>
            </div>
            <div>
              <label>{{ t('avance_rs') }}<input v-model="rsForm.identifier" placeholder="https://api.exemple.fr" /><input v-model="rsForm.name" placeholder="API" /><input v-model="rsForm.scopes" placeholder="lire,ecrire" /></label>
              <button class="secondary" @click="creerRS">{{ t('create') }}</button>
              <ul><li v-for="rs in avance?.resourceServers ?? []" :key="rs.Identifier" class="mono">{{ rs.Identifier }} · {{ (rs.Scopes ?? []).map((s: any) => s.ScopeName).join(', ') }}</li></ul>
            </div>
            <div>
              <label>{{ t('avance_idp') }}<input v-model="idpForm.name" placeholder="Google" /><input v-model="idpForm.type" placeholder="OIDC" /></label>
              <button class="secondary" @click="creerIdP">{{ t('create') }}</button>
              <ul><li v-for="idp in avance?.identityProviders ?? []" :key="idp.ProviderName" class="mono">{{ idp.ProviderName }} · {{ idp.ProviderType }}</li></ul>
            </div>
          </div>
        </article>
      </section>

      <section v-if="view === 'extensions'" class="stack">
        <p v-if="extensionsError" class="card error">{{ extensionsError }}</p>
        <p class="card hint">{{ t('ext_simulated_note') }}</p>
        <div class="grid two">
          <article class="card">
            <h2>{{ t('ext_oidc') }}</h2>
            <p class="muted">{{ t('ext_oidc_desc') }}</p>
            <ul class="mono">
              <li>discovery : {{ extensions?.discoveryUrl }}</li>
              <li>authorize : {{ extensions?.authorizeUrl }}</li>
              <li>token : {{ extensions?.tokenUrl }}</li>
              <li>userInfo : {{ extensions?.userInfoUrl }}</li>
              <li>logout : {{ extensions?.logoutUrl }}</li>
            </ul>
            <h3>{{ t('ext_clients') }}</h3>
            <ul>
              <li v-for="c in extensions?.clients ?? []" :key="c.id">
                <b>{{ c.name }}</b> <span class="mono muted">{{ c.id }}</span>
                <span v-if="c.callbackUrls?.length" class="mono"> · {{ c.callbackUrls.join(', ') }}</span>
                <a :href="c.loginUrl" target="_blank" rel="noopener">Hosted UI</a>
              </li>
            </ul>
            <h3>{{ t('ext_idp') }}</h3>
            <ul>
              <li v-for="idp in extensions?.identityProviders ?? []" :key="idp.name" class="mono">
                {{ idp.name }} · {{ idp.type }} · {{ idp.issuer || idp.metadataUrl }}
              </li>
            </ul>
          </article>
          <article class="card">
            <h2>{{ t('ext_webhooks') }}</h2>
            <p class="muted">{{ t('ext_webhooks_desc') }}</p>
            <label><textarea v-model="webhooksTexte" rows="6" placeholder="pre-signup=http://localhost:4000/pre-signup"></textarea></label>
            <button class="primary" @click="sauverWebhooks">{{ t('ext_save_webhooks') }}</button>
          </article>
        </div>
        <div class="grid two">
          <article class="card">
            <h2>{{ t('ext_identity') }}</h2>
            <p class="muted">{{ t('ext_identity_desc') }}</p>
            <ul>
              <li v-for="ip in extensions?.identityPools ?? []" :key="ip.id">
                <b>{{ ip.name }}</b> <span class="mono muted">{{ ip.id }}</span>
                <span class="mono"> · {{ ip.authenticatedRole }}</span>
                <span v-for="r in ip.roleRules ?? []" :key="r.claim + r.value" class="mono"> · {{ r.claim }}={{ r.value }} → {{ r.role }}</span>
                <button class="link" @click="supprimerIdentityPool(ip.id)">{{ t('avance_forget') }}</button>
              </li>
            </ul>
            <label>{{ t('ext_identity_name') }}<input v-model="identityPoolForm.name" placeholder="mon-app-identity" /></label>
            <label class="check"><input type="checkbox" v-model="identityPoolForm.allowUnauthenticated" /> {{ t('ext_allow_guest') }}</label>
            <button class="primary" @click="creerIdentityPool">{{ t('create') }}</button>
          </article>
          <article class="card">
            <h2>{{ t('ext_passkeys') }}</h2>
            <ul v-if="extensions?.passkeys?.length">
              <li v-for="(p, i) in extensions.passkeys" :key="i" class="mono">
                {{ p.username }} · {{ p.credentialId || p.federated }}
              </li>
            </ul>
            <p v-else class="muted">{{ t('ext_no_passkey') }}</p>
          </article>
        </div>
      </section>

      <!-- Aide -->
      <section v-if="view === 'aide'" class="grid two">
        <article class="card"><h2>{{ t('help_secret_title') }}</h2><p>{{ t('help_secret_body') }}</p></article>
        <article class="card"><h2>{{ t('help_challenge_title') }}</h2><p>{{ t('help_challenge_body') }}</p></article>
        <article class="card">
          <h2>{{ t('help_jwks_title') }}</h2><p>{{ t('help_jwks_body') }}</p>
          <p v-if="jwksUrl" class="mono muted">{{ jwksUrl }}</p>
          <button v-if="jwksUrl" class="secondary" @click="copy(jwksUrl, t('jwks_url'))">{{ t('copy_jwks') }}</button>
        </article>
        <article class="card"><h2>{{ t('help_precedence_title') }}</h2><p>{{ t('help_precedence_body') }}</p></article>
        <article class="card"><h2>{{ t('help_flows_title') }}</h2><p>{{ t('help_flows_body') }}</p></article>
        <article class="card"><h2>{{ t('help_temp_title') }}</h2><p>{{ t('help_temp_body') }}</p></article>
      </section>
    </main>

    <!-- Fiche utilisateur -->
    <div v-if="selectedUser" class="overlay" @click.self="selectedUser = null">
      <article class="drawer card">
        <div class="row between"><h2>{{ selectedUser.name }}</h2><button class="ghost" @click="selectedUser = null">{{ t('close') }}</button></div>
        <p class="muted">{{ selectedUser.email }} · <span class="mono">{{ selectedUser.sub }}</span></p>
        <dl class="claims">
          <div><dt>{{ t('status_col') }}</dt><dd>{{ selectedUser.status }} <small class="mono muted">{{ selectedUser.rawStatus }}</small></dd></div>
          <div><dt>{{ t('username_label') }}</dt><dd class="mono">{{ selectedUser.username }}</dd></div>
          <div><dt>{{ t('mfa') }}</dt><dd>{{ selectedUser.mfa ? t('mfa_enrolled') : t('mfa_not_enrolled') }}</dd></div>
          <div><dt>{{ t('created_at') }}</dt><dd>{{ selectedUser.created }}</dd></div>
          <div><dt>{{ t('last_login') }}</dt><dd>{{ selectedUser.lastLogin }}</dd></div>
        </dl>
        <h3>{{ t('edit_user') }}</h3>
        <label>{{ t('name') }}<input v-model="editUser.name" /></label>
        <label>{{ t('email') }}<input v-model="editUser.email" type="email" /></label>
        <fieldset class="check-list">
          <legend>{{ t('groups_label') }}</legend>
          <label v-for="g in groups" :key="g.name" class="check">
            <input type="checkbox" :value="g.name" v-model="editUser.groups" /> <span class="mono">{{ g.name }}</span>
          </label>
          <p v-if="!groups.length" class="muted">{{ t('no_groups_yet') }}</p>
        </fieldset>
        <p v-if="editUser.error" class="error">{{ editUser.error }}</p>
        <button class="primary" :disabled="editUser.busy" @click="submitEditUser">{{ editUser.busy ? t('saving') : t('save_changes') }}</button>
        <div class="actions">
          <button v-if="selectedUser.rawStatus === 'UNCONFIRMED' || selectedUser.status === 'À confirmer'" class="secondary" @click="askUserAction('confirm', 'confirm_user_msg', 'confirm_user', false)">{{ t('confirm_user') }}</button>
          <button v-if="selectedUser.rawStatus !== 'DISABLED' && selectedUser.status !== 'Désactivé'" class="secondary" @click="askUserAction('disable', 'disable_msg', 'disable_user', false)">{{ t('disable_user') }}</button>
          <button v-else class="secondary" @click="askUserAction('enable', 'enable_msg', 'enable_user', false)">{{ t('enable_user') }}</button>
          <button class="secondary" @click="askUserAction('reset', 'reset_msg', 'reset_password', false)">{{ t('reset_password') }}</button>
          <button class="secondary" @click="askUserAction('signout', 'signout_msg', 'signout_all', false)">{{ t('signout_all') }}</button>
          <button class="secondary" @click="setPasswordForm = { password: '', permanent: true, error: '', busy: false }">{{ t('set_password') }}</button>
          <button class="secondary" @click="voirCodesUtilisateur(selectedUser.email)">{{ t('pending_codes_user', { n: codesUtilisateur(selectedUser.email) }) }}</button>
          <button class="danger" @click="askUserAction('delete', 'delete_user_msg', 'delete_user', true)">{{ t('delete_user') }}</button>
        </div>
      </article>
    </div>

    <!-- Création utilisateur -->
    <div v-if="userCreate" class="overlay" @click.self="userCreate = null">
      <article class="modal card">
        <h2>{{ t('user_create_title') }}</h2>
        <p class="muted">{{ t('user_create_desc') }}</p>
        <label>{{ t('name') }}<input v-model="userCreate.name" :placeholder="t('user_name_ph')" /></label>
        <label>{{ t('email') }}<input v-model="userCreate.email" type="email" :placeholder="t('user_email_ph')" /></label>
        <fieldset class="check-list">
          <legend>{{ t('password_kind') }}</legend>
          <label class="check"><input type="radio" :value="false" v-model="userCreate.temporary" /> {{ t('permanent') }}</label>
          <p class="field-help">{{ t('permanent_help') }}</p>
          <label class="check"><input type="radio" :value="true" v-model="userCreate.temporary" /> {{ t('temporary') }}</label>
          <p class="field-help">{{ t('temporary_help') }}</p>
        </fieldset>
        <label>{{ userCreate.temporary ? t('password_optional_temp') : t('password') }}
          <input v-model="userCreate.password" type="password" autocomplete="new-password" /></label>
        <fieldset class="check-list">
          <legend>{{ t('groups_label') }}</legend>
          <label v-for="g in groups" :key="g.name" class="check">
            <input type="checkbox" :value="g.name" v-model="userCreate.groups" /> <span class="mono">{{ g.name }}</span>
          </label>
          <p v-if="!groups.length" class="muted">{{ t('no_groups_yet') }}</p>
        </fieldset>
        <p v-if="userCreate.error" class="error">{{ userCreate.error }}</p>
        <div class="row end">
          <button class="ghost" @click="userCreate = null">{{ t('cancel') }}</button>
          <button class="primary" :disabled="userCreate.busy" @click="submitCreateUser">{{ userCreate.busy ? t('saving') : t('create') }}</button>
        </div>
      </article>
    </div>

    <!-- Pool : création / édition -->
    <div v-if="poolForm" class="overlay" @click.self="poolForm = null">
      <article class="modal card">
        <h2>{{ poolForm.id ? t('pool_edit') : t('pool_create') }}</h2>
        <p class="muted">{{ t('pool_form_desc') }}</p>
        <label>{{ t('name') }}<input v-model="poolForm.name" :placeholder="t('pool_name_ph')" /></label>
        <label>{{ t('mfa') }}
          <select v-model="poolForm.mfa">
            <option value="OFF">{{ t('mfa_off') }} (OFF)</option>
            <option value="OPTIONAL">{{ t('mfa_optional') }} (OPTIONAL)</option>
            <option value="ON">{{ t('mfa_on') }} (ON)</option>
          </select>
        </label>
        <p class="field-help">{{ t('mfa_help') }}</p>
        <fieldset class="check-list">
          <legend>{{ t('policy_label') }}</legend>
          <label>{{ t('min_length') }}<input v-model.number="poolForm.minimumLength" type="number" min="6" max="99" /></label>
          <label class="check"><input type="checkbox" v-model="poolForm.requireUppercase" /> {{ t('require_upper') }}</label>
          <label class="check"><input type="checkbox" v-model="poolForm.requireLowercase" /> {{ t('require_lower') }}</label>
          <label class="check"><input type="checkbox" v-model="poolForm.requireNumbers" /> {{ t('require_numbers') }}</label>
          <label class="check"><input type="checkbox" v-model="poolForm.requireSymbols" /> {{ t('require_symbols') }}</label>
        </fieldset>
        <p v-if="poolForm.error" class="error">{{ poolForm.error }}</p>
        <div class="row end">
          <button class="ghost" @click="poolForm = null">{{ t('cancel') }}</button>
          <button class="primary" :disabled="poolForm.busy" @click="submitPool">{{ poolForm.busy ? t('saving') : poolForm.id ? t('save') : t('create') }}</button>
        </div>
      </article>
    </div>

    <!-- Pool : suppression -->
    <div v-if="deletePoolState" class="overlay" @click.self="deletePoolState = null">
      <article class="modal card">
        <h2>{{ t('delete_pool_title') }}</h2>
        <p class="error">{{ t('delete_pool_warn', { name: deletePoolState.pool.name }) }}</p>
        <label>{{ t('type_name_confirm') }} : <span class="mono">{{ deletePoolState.pool.name }}</span>
          <input v-model="deletePoolState.input" autocomplete="off" /></label>
        <p v-if="deletePoolState.error" class="error">{{ deletePoolState.error }}</p>
        <div class="row end">
          <button class="ghost" @click="deletePoolState = null">{{ t('cancel') }}</button>
          <button class="danger" :disabled="deletePoolState.busy || deletePoolState.input !== deletePoolState.pool.name" @click="submitDeletePool">{{ t('delete_forever') }}</button>
        </div>
      </article>
    </div>

    <!-- Application : création / édition -->
    <div v-if="clientForm" class="overlay" @click.self="clientForm = null">
      <article class="modal card wide">
        <h2>{{ clientForm.id ? t('client_edit') : t('client_create') }}</h2>
        <p class="muted">{{ t('client_form_desc') }}</p>
        <label>{{ t('name') }}<input v-model="clientForm.name" :placeholder="t('client_name_ph')" /></label>
        <template v-if="!clientForm.id">
          <label class="check"><input type="checkbox" v-model="clientForm.generateSecret" /> {{ t('generate_secret') }}</label>
          <p class="field-help">{{ t('generate_secret_help') }}</p>
        </template>
        <fieldset class="check-list">
          <legend>{{ t('flows_label') }}</legend>
          <template v-for="flow in FLOW_DEFS" :key="flow.id">
            <label class="check"><input type="checkbox" :value="flow.id" v-model="clientForm.flows" /> {{ t(flow.label) }}</label>
            <p class="field-help mono">{{ t(flow.desc) }}</p>
          </template>
        </fieldset>
        <div class="form-grid">
          <label>{{ t('access_ttl') }}<input v-model.number="clientForm.accessTtlMin" type="number" min="5" max="1440" />
            <small class="field-help">{{ t('access_ttl_help') }}</small></label>
          <label>{{ t('refresh_ttl') }}<input v-model.number="clientForm.refreshTtlDays" type="number" min="1" max="3650" />
            <small class="field-help">{{ t('refresh_ttl_help') }}</small></label>
        </div>
        <p v-if="clientForm.error" class="error">{{ clientForm.error }}</p>
        <div class="row end">
          <button class="ghost" @click="clientForm = null">{{ t('cancel') }}</button>
          <button class="primary" :disabled="clientForm.busy" @click="submitClient">{{ clientForm.busy ? t('saving') : clientForm.id ? t('save') : t('create') }}</button>
        </div>
      </article>
    </div>

    <!-- Secret affiché une seule fois -->
    <div v-if="secretOnce" class="overlay">
      <article class="modal card">
        <h2>{{ t('secret_once_title') }}</h2>
        <p class="muted">{{ secretOnce.clientName }}</p>
        <p class="error">{{ t('secret_once_warn') }}</p>
        <div class="secret-box mono">{{ secretOnce.secret }}</div>
        <div class="row end">
          <button class="secondary" @click="copy(secretOnce.secret, t('client_secret'))">{{ t('copy') }}</button>
          <button class="primary" @click="secretOnce = null">{{ t('secret_done') }}</button>
        </div>
      </article>
    </div>

    <!-- Groupe : création / édition -->
    <div v-if="groupForm" class="overlay" @click.self="groupForm = null">
      <article class="modal card">
        <h2>{{ groupForm.originalName ? t('group_edit') : t('group_create') }}</h2>
        <label>{{ t('name') }}
          <input v-model="groupForm.name" :placeholder="t('group_name_ph')" :disabled="!!groupForm.originalName" /></label>
        <p v-if="!groupForm.originalName" class="field-help">{{ t('group_name_help') }}</p>
        <label>{{ t('description') }}<input v-model="groupForm.description" /></label>
        <label>{{ t('precedence') }}<input v-model.number="groupForm.precedence" type="number" min="0" /></label>
        <p class="field-help">{{ t('precedence_help') }}</p>
        <p v-if="groupForm.error" class="error">{{ groupForm.error }}</p>
        <div class="row end">
          <button class="ghost" @click="groupForm = null">{{ t('cancel') }}</button>
          <button class="primary" :disabled="groupForm.busy" @click="submitGroup">{{ groupForm.busy ? t('saving') : groupForm.originalName ? t('save') : t('create') }}</button>
        </div>
      </article>
    </div>

    <!-- Groupe : membres -->
    <div v-if="membersForm" class="overlay" @click.self="membersForm = null">
      <article class="modal card wide">
        <h2>{{ t('members_of', { name: membersForm.group.name }) }}</h2>
        <p class="muted">{{ t('members_help') }}</p>
        <fieldset class="check-list scroll-list">
          <label v-for="u in users" :key="u.sub" class="check">
            <input type="checkbox" :value="u.username || u.email" v-model="membersForm.selected" />
            <span><b>{{ u.name }}</b> <span class="muted">{{ u.email }}</span></span>
          </label>
          <p v-if="!users.length" class="muted">{{ t('no_users_yet') }}</p>
        </fieldset>
        <p v-if="membersForm.error" class="error">{{ membersForm.error }}</p>
        <div class="row end">
          <button class="ghost" @click="membersForm = null">{{ t('cancel') }}</button>
          <button class="primary" :disabled="membersForm.busy" @click="submitMembers">{{ membersForm.busy ? t('saving') : t('save_members') }}</button>
        </div>
      </article>
    </div>

    <!-- Définir un mot de passe -->
    <div v-if="setPasswordForm" class="overlay" @click.self="setPasswordForm = null">
      <article class="modal card">
        <h2>{{ t('set_password_title') }}</h2>
        <p class="muted">{{ selectedUser?.email }}</p>
        <label>{{ t('new_password') }}<input v-model="setPasswordForm.password" type="password" autocomplete="new-password" /></label>
        <fieldset class="check-list">
          <label class="check"><input type="radio" :value="true" v-model="setPasswordForm.permanent" /> {{ t('permanent_password') }}</label>
          <label class="check"><input type="radio" :value="false" v-model="setPasswordForm.permanent" /> {{ t('temporary_password') }}</label>
        </fieldset>
        <p v-if="setPasswordForm.error" class="error">{{ setPasswordForm.error }}</p>
        <div class="row end">
          <button class="ghost" @click="setPasswordForm = null">{{ t('cancel') }}</button>
          <button class="primary" :disabled="setPasswordForm.busy" @click="submitSetPassword">{{ setPasswordForm.busy ? t('saving') : t('apply') }}</button>
        </div>
      </article>
    </div>

    <!-- Réinitialisation complète -->
    <div v-if="resetState" class="overlay" @click.self="resetState = null">
      <article class="modal card">
        <h2>{{ t('reset_confirm_title') }}</h2>
        <p class="error">{{ t('reset_warn') }}</p>
        <label>{{ t('type_reset') }}<input v-model="resetState.input" autocomplete="off" placeholder="RESET" /></label>
        <p v-if="resetState.error" class="error">{{ resetState.error }}</p>
        <div class="row end">
          <button class="ghost" @click="resetState = null">{{ t('cancel') }}</button>
          <button class="danger" :disabled="resetState.busy || resetState.input !== 'RESET'" @click="submitReset">{{ t('reset_button') }}</button>
        </div>
      </article>
    </div>

    <!-- Recherche globale Ctrl+K -->
    <div v-if="paletteOuverte" class="overlay" @click.self="paletteOuverte = false">
      <article class="modal card palette" role="dialog" :aria-label="t('search_global')">
        <input ref="paletteInput" v-model="paletteQuery" type="search" :placeholder="t('search_global_ph')"
          @keydown="touchePalette" @input="paletteIndex = 0" />
        <ul class="palette-results">
          <li v-for="(r, i) in resultatsPalette" :key="r.kind + r.label + r.sub"
            :class="{ active: i === paletteIndex }" @click="choisirPalette(r)" @mouseenter="paletteIndex = i">
            <span class="pill soft">{{ r.kind }}</span><b>{{ r.label }}</b><span class="muted">{{ r.sub }}</span>
          </li>
          <li v-if="!resultatsPalette.length" class="empty">{{ t('search_no_result') }}</li>
        </ul>
      </article>
    </div>

    <!-- Confirmation générique -->
    <div v-if="confirmState" class="overlay" @click.self="confirmState = null">
      <article class="modal card">
        <h2>{{ confirmState.title }}</h2>
        <p>{{ confirmState.message }}</p>
        <p v-if="confirmState.error" class="error">{{ confirmState.error }}</p>
        <div class="row end">
          <button class="ghost" @click="confirmState = null">{{ t('cancel') }}</button>
          <button :class="confirmState.danger ? 'danger' : 'primary'" :disabled="confirmState.busy" @click="runConfirm">
            {{ confirmState.busy ? t('saving') : confirmState.confirmLabel }}
          </button>
        </div>
      </article>
    </div>

    <div v-if="toast" class="toast">{{ toast }}</div>
  </div>
</template>
