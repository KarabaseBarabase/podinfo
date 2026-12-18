pipeline {
    agent any

    options {
        disableConcurrentBuilds()
        skipDefaultCheckout(true)
        timeout(time: 45, unit: 'MINUTES')
    }

    environment {
        IMAGE_NAME = 'releaseguard-podinfo'
    }

    stages {
        stage('Checkout') {
            steps {
                deleteDir()
                checkout scm

                script {
                    env.GIT_VERSION = sh(
                        script: 'git rev-parse --short=12 HEAD',
                        returnStdout: true
                    ).trim()

                    env.APP_IMAGE = "${IMAGE_NAME}:${GIT_VERSION}"
                }

                echo "Building ${APP_IMAGE}"
            }
        }

        stage('Go Tests') {
            steps {
                sh '''
                    docker run --rm \
                      -v "$PWD:/app:ro" \
                      -v releaseguard-go-mod:/go/pkg/mod \
                      -v releaseguard-go-cache:/root/.cache/go-build \
                      -w /app \
                      golang:1.27 \
                      go test -p 2 ./...
                '''
            }
        }

        stage('SonarQube') {
            steps {
                withCredentials([
                    string(
                        credentialsId: 'sonar-token',
                        variable: 'SONAR_TOKEN'
                    )
                ]) {
                    sh '''
                        set +x

                        docker run --rm \
                          --network releaseguard-sonar-net \
                          -e SONAR_HOST_URL=http://releaseguard-sonar:9000 \
                          -e SONAR_TOKEN \
                          -e SONAR_USER_HOME=/tmp/sonar \
                          -v "$PWD:/usr/src:ro" \
                          sonarsource/sonar-scanner-cli \
                          -Dsonar.working.directory=/tmp/analysis
                    '''
                }
            }
        }

        stage('Dependency Scan') {
            steps {
                sh '''
                    docker run --rm \
                      -v "$PWD:/src:ro" \
                      -v releaseguard-trivy:/root/.cache/trivy \
                      aquasec/trivy:latest fs \
                      --scanners vuln \
                      --severity HIGH,CRITICAL \
                      --ignore-unfixed \
                      --exit-code 1 \
                      /src
                '''
            }
        }

        stage('Docker Build') {
            steps {
                sh '''
                    docker build --pull \
                      --build-arg REVISION="$GIT_VERSION" \
                      -t "$APP_IMAGE" .
                '''
            }
        }

        stage('Image Scan') {
            steps {
                sh '''
                    docker save "$APP_IMAGE" \
                      -o "$WORKSPACE/releaseguard-image.tar"

                    docker run --rm \
                      -v "$WORKSPACE/releaseguard-image.tar:/image.tar:ro" \
                      -v releaseguard-trivy:/root/.cache/trivy \
                      aquasec/trivy:latest image \
                      --input /image.tar \
                      --scanners vuln \
                      --severity HIGH,CRITICAL \
                      --ignore-unfixed \
                      --exit-code 1
                '''
            }
            post {
                always {
                    sh 'rm -f "$WORKSPACE/releaseguard-image.tar"'
                }
            }
        }

        stage('Deploy') {
            steps {
                sh '''
                    ansible-playbook \
                      devops/ansible/deploy.yml \
                      -e "app_image=$APP_IMAGE"
                '''
            }
        }

        stage('Health Check') {
            steps {
                sh '''
                    curl --fail --silent --show-error \
                      -o /dev/null \
                      -w "HTTP %{http_code}\\n" \
                      http://127.0.0.1:8081/
                '''
            }
        }
    }

    post {
        success {
            echo 'Release completed'
        }
        failure {
            echo 'Release blocked or deployment failed'
        }
    }
}
