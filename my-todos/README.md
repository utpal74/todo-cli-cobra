# my-todos — Docker

Build the Docker image (run from the `my-todos` directory):

```bash
docker build -t my-todos:latest -f Dockerfile .
```

Run the container exposing port 8080:

```bash
docker run --rm -p 8080:8080 my-todos:latest
```

If your app reads `PORT` from the environment, override it when running:

```bash
docker run --rm -p 8080:8080 -e PORT=8080 my-todos:latest
```
