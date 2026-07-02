CREATE TYPE "stockInStatus" AS ENUM ('ORDER', 'RECEIVED');

CREATE TYPE "stockMutationType" AS ENUM ('IN', 'OUT');

CREATE TABLE "products" (
    "id" SERIAL PRIMARY KEY,
    "name" VARCHAR(255) NOT NULL,
    "isActive" BOOLEAN NOT NULL DEFAULT TRUE,
    "availableStock" INT NOT NULL DEFAULT 0,
    "holdStock" INT NOT NULL DEFAULT 0,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deletedAt" TIMESTAMP(3)
);

CREATE TABLE "stockIn" (
    "id" SERIAL PRIMARY KEY,
    "date" TIMESTAMP(3) NOT NULL,
    "referenceId" VARCHAR(50) UNIQUE,
    "status" "stockInStatus" NOT NULL DEFAULT 'ORDER',
    "note" TEXT,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deletedAt" TIMESTAMP(3)
);

CREATE TABLE "stockInItems" (
    "id" SERIAL PRIMARY KEY,
    "stockInId" INT NOT NULL REFERENCES "stockIn" ("id") ON DELETE CASCADE,
    "productId" INT NOT NULL REFERENCES "products" ("id") ON DELETE CASCADE,
    "quantity" INT NOT NULL,
    "price" INT NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "stockOut" (
    "id" SERIAL PRIMARY KEY,
    "date" TIMESTAMP(3) NOT NULL,
    "referenceId" VARCHAR(50) UNIQUE,
    "purpose" VARCHAR(255) NOT NULL,
    "note" TEXT,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "deletedAt" TIMESTAMP(3)
);

CREATE TABLE "stockOutItems" (
    "id" SERIAL PRIMARY KEY,
    "stockOutId" INT NOT NULL REFERENCES "stockOut" ("id") ON DELETE CASCADE,
    "productId" INT NOT NULL REFERENCES "products" ("id") ON DELETE CASCADE,
    "quantity" INT NOT NULL,
    "price" INT NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE "stockMutations" (
    "id" SERIAL PRIMARY KEY,
    "date" TIMESTAMP(3) NOT NULL,
    "productId" INT NOT NULL REFERENCES "products" ("id") ON DELETE CASCADE,
    "quantity" INT NOT NULL,
    "price" INT NOT NULL,
    "type" "stockMutationType" NOT NULL,
    "referenceId" INT NOT NULL,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP
);