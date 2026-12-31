# escape=`
# Server Core LTSC 2022 by default. The host supplies licensed MSVC and Windows Kits.
ARG SERVERCORE=mcr.microsoft.com/windows/servercore@sha256:0b20e2a69f6596cccca3921b52c6d7c3590fe462885b33c9b2e65f5205357764
FROM ${SERVERCORE}
COPY deps/ C:/deps/
COPY go/ C:/go/
ENV GOROOT=C:\go GOTOOLCHAIN=local
RUN C:\deps\bin\protoc.exe --version && C:\go\bin\go.exe version
