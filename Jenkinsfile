pipeline {
    agent any

    environment {
        ANSIBLE_HOST_KEY_CHECKING = 'False'
        ANSIBLE_CONFIG = "${WORKSPACE}/ansible/ansible.cfg"
    }

    stages {
        stage('Подготовка окружения') {
            steps {
                ansiblePlaybook(
                    playbook: 'ansible/firstPlaybook.yml',
                    inventory: 'ansible/inventory/hosts',
                    credentialsId: 'vm-ssh-key',
                    tags: 'install,clone'
                )
            }
        }
        stage('Запуск приложений') {
            steps {
                ansiblePlaybook(
                    playbook: 'ansible/firstPlaybook.yml',
                    inventory: 'ansible/inventory/hosts',
                    credentialsId: 'vm-ssh-key',
                    tags: 'start'
                )
            }
        }
    }
}
