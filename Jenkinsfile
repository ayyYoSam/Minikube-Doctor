pipeline {
    agent any

    options {
        timestamps()
        timeout(time: 20, unit: 'MINUTES')
        disableConcurrentBuilds()
    }

    environment {
        APP_NAME = 'minikube-doctor'
        VERSION = "0.0.0-${BUILD_NUMBER}"
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Environment') {
            steps {
                sh '''
                    echo "Go version:"
                    go version

                    echo "Go environment:"
                    go env GOOS GOARCH CGO_ENABLED

                    echo "Make version:"
                    make --version
                '''
            }
        }

        stage('Dependencies') {
            steps {
                sh 'go mod verify'
            }
        }

        stage('Format Check') {
            steps {
                sh '''
                    if [ -n "$(gofmt -l $(find . -name '*.go' -not -path './vendor/*'))" ]; then
                        echo "Go files need formatting."
                        gofmt -l $(find . -name '*.go' -not -path './vendor/*')
                        exit 1
                    fi
                '''
            }
        }

        stage('Static Analysis') {
            steps {
                sh 'make vet'
            }
        }

        stage('Tests') {
            steps {
                sh 'make test'
            }
        }

        stage('Race Detection') {
            steps {
                sh 'make test-race'
            }
        }

        stage('Build') {
            steps {
                sh 'make build VERSION=${VERSION}'
            }
        }
    }

    post {
        success {
            echo 'Minikube Doctor pipeline completed successfully.'
        }

        failure {
            echo 'Minikube Doctor pipeline failed. Check the stage logs.'
        }

        always {
            archiveArtifacts(
                artifacts: 'bin/**',
                allowEmptyArchive: true,
                fingerprint: true
            )
        }
    }
}