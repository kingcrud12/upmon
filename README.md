# upmon

upmon surveille la disponibilité de sites web : il visite chaque adresse à intervalle régulier, mesure son temps de réponse et signale les pannes.

L'application est volontairement petite. Le cœur du projet est la chaîne qui l'entoure : un `git push` la teste, la construit et la déploie sur un serveur AWS créé par du code.

## Architecture

```mermaid
flowchart LR
    dev[git push] --> tests[Tests]
    tests -->|réussis| image[Image Docker]
    image --> registre[(ghcr.io)]
    image --> ansible[Ansible]
    terraform[Terraform] --> serveur
    ansible --> serveur[Serveur AWS]
    registre --> serveur
    serveur --> upmon[upmon]
    upmon --> sites[Sites surveillés]
```

| Outil               | Rôle                                               |
| ------------------- | -------------------------------------------------- |
| Go                  | l'application                                      |
| Docker              | une image légère, qui ne tourne pas en root        |
| GitHub Actions      | tests, construction et déploiement                 |
| Terraform           | création du serveur et du pare-feu sur AWS         |
| Ansible             | installation de Docker et déploiement d'upmon      |
| Prometheus, Grafana | historique, graphiques et règle d'alerte, en local |

## Démarrage rapide

Il faut Docker et Docker Compose.

```bash
git clone https://github.com/VOTRE_COMPTE/upmon.git
cd upmon
docker compose up -d --build
curl http://127.0.0.1:3010/health
```

| Service    | Adresse                     |
| ---------- | --------------------------- |
| upmon      | http://127.0.0.1:3010/sites |
| Prometheus | http://127.0.0.1:9090       |
| Grafana    | http://127.0.0.1:3000       |

Pour tout arrêter : `docker compose down`.

## Configuration

| Variable     | Rôle                                               | Par défaut  |
| ------------ | -------------------------------------------------- | ----------- |
| `SITES`      | adresses à surveiller, séparées par des virgules   | aucune      |
| `INTERVALLE` | temps entre deux vérifications (`30s`, `1m`, `1h`) | `1m`        |
| `HOST`       | adresse d'écoute ; `0.0.0.0` dans un conteneur     | `127.0.0.1` |
| `PORT`       | port d'écoute                                      | `3010`      |

## API

| Route          | Réponse                           |
| -------------- | --------------------------------- |
| `GET /health`  | `ok` si l'application fonctionne  |
| `GET /sites`   | l'état de chaque site, en JSON    |
| `GET /metrics` | les mesures, au format Prometheus |

Exemple pour `/sites` :

```json
{
  "https://example.com": {
    "en_ligne": true,
    "code": 200,
    "duree_ms": 27,
    "verifie": "2026-12-24T14:17:49Z"
  }
}
```

Un site est considéré hors ligne s'il ne répond pas en 10 secondes, ou s'il renvoie un code 500 ou supérieur.

## Tests

```bash
gofmt -l .
go vet ./...
go test ./... -v
```

Les tests utilisent un faux site local : leur résultat ne dépend d'aucun site réel.

## Déploiement

### 1. Créer le serveur

Il faut Terraform et un accès AWS configuré avec `aws configure`.

```bash
cd terraform
terraform init
terraform plan
terraform apply
terraform output ip
```

Le serveur se supprime seul 4 heures après sa création, pour éviter une facture oubliée. Pour le supprimer avant : `terraform destroy`.

### 2. Le préparer

Créez `ansible/inventory.ini` avec l'adresse obtenue :

```ini
[servers]
upmon ansible_host=ADRESSE_DU_SERVEUR

[servers:vars]
ansible_user=ubuntu
ansible_ssh_private_key_file=~/.ssh/VOTRE_CLE
ansible_ssh_common_args=-o StrictHostKeyChecking=accept-new
```

```bash
cd ansible
ansible servers -m ping
ansible-playbook server.yaml
```

### 3. Déployer

Deux secrets sont nécessaires dans GitHub :

| Secret      | Contenu                                               |
| ----------- | ----------------------------------------------------- |
| `SSH_KEY`   | la clé privée réservée au déploiement                 |
| `SERVER_IP` | l'adresse du serveur, à mettre à jour s'il est recréé |

Chaque fusion sur `main` lance ensuite la pipeline :

| Événement                       | Tests | Déploiement |
| ------------------------------- | ----- | ----------- |
| pull request                    | oui   | non         |
| push sur `main`, tests réussis  | oui   | oui         |
| push sur `main`, tests en échec | oui   | bloqué      |

### Revenir en arrière

Chaque image porte le numéro de son commit. Pour remettre une version précédente en ligne :

```bash
gh workflow run cd.yaml -f version=NUMERO_COMPLET_DU_COMMIT
```

## Organisation du projet

```
.
├── .github/workflows/cd.yaml   pipeline de tests et de déploiement
├── ansible/                    préparation du serveur et déploiement
├── cmd/                        point d'entrée de l'application
├── internal/                   surveillance, routes et métriques
├── monitoring/                 configuration de Prometheus et alertes
├── terraform/                  serveur et pare-feu AWS
├── tests/                      tests de la surveillance
├── Dockerfile
└── docker-compose.yml
```

## Choix techniques

- **Terraform crée, Ansible configure.** Le serveur peut être détruit et reconstruit en quelques commandes.
- **La pipeline réutilise le playbook Ansible.** GitHub Actions décide quand déployer, Ansible sait comment.
- **upmon n'écoute que sur `127.0.0.1` côté serveur.** Il n'est pas exposé à Internet.
- **Une clé SSH dédiée au déploiement.** Elle n'ouvre aucun autre serveur.

## Limites connues

- L'état des sites est gardé en mémoire : il est perdu à chaque redémarrage.
- Le port SSH du serveur de test est ouvert à toutes les adresses, car celles de GitHub Actions changent. L'accès exige une clé.
- Les alertes sont visibles dans Prometheus, mais ne sont pas encore envoyées par e-mail.
- La surveillance avec Prometheus et Grafana tourne en local, pas encore sur le serveur.
