# Go Auction Engine

## Descripción

`Go Auction Engine` es un proyecto educativo que busca simular el funcionamiento de una casa de subastas inspirada en sistemas `MMO`.

## Objetivos

Implementar las reglas y operaciones principales de un sistema de subastas, comprendiendo cómo representar sus entidades, validar operaciones y mantener la consistencia de los datos.

## Estado actual

El proyecto se encuentra en una etapa inicial de desarrollo.
Actualmente cuenta con una estructura básica en Go y un primer modelo para representar jugadores (`Player`).

## Tecnologías

El proyecto está desarrollado en Go (Golang).

## Estructura del proyecto

```text
go-auction-engine/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   └── auction/
│       ├── auction.go
│       └── player.go
└── go.mod
```

## Próximos pasos
  - Completar el modelo de subasta.
  - Implementar las reglas básicas del negocio.
  - Incorporar validaciones para las operaciones principales.
  - Crear pruebas para verificar el comportamiento del sistema.
