# syntax=docker/dockerfile:1
# Context: the repo root. Targets: recipe, ark-cli and ark-cli-dev.

FROM scratch AS recipe
ARG VERSION=dev
ARG MIN_CLI
LABEL io.ark.recipe.min-cli="${MIN_CLI}" org.opencontainers.image.version="${VERSION}"
# Only the files the recipe ID is hashed over (container/recipe.go); the Go files stay out.
COPY container/.dockerignore container/base.dockerfile container/dockerfile container/dockerfile.files container/dockerfile.labels /recipe/
# work is the SteamCMD download folder of files/build.sh, about 12 GB.
COPY --exclude=**/__pycache__ --exclude=work container/files /recipe/files/
COPY --exclude=**/__pycache__ container/scripts /recipe/scripts/
# Never run: without a CMD no container can be created to copy /recipe out of.
CMD ["/not-runnable"]

FROM scratch AS ark-cli
ARG VERSION=dev
ARG ARK_CLI_BINARY=app/ark-cli/ark-cli
LABEL org.opencontainers.image.version="${VERSION}"
ENV ARK_SKIP_UPDATE_CHECK=1
COPY ${ARK_CLI_BINARY} /ark-cli
ENTRYPOINT ["/ark-cli"]
CMD ["run", "scheduler"]

FROM ark-cli AS ark-cli-dev
COPY --from=recipe /recipe /recipe
ENV ARK_RECIPE=/recipe
