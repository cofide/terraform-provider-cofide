kubernetes_selectors = [
  {
    type  = "k8s"
    value = "container-image:docker.io/example/test:v2"
  },
  {
    type  = "unix"
    value = "uid:1000"
  }
]
