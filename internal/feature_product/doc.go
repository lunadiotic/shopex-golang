// Package feature_product encapsulates the Product Catalog domain.
// 
// Boundaries:
// This package manages Categories and Products. It exposes methods to read the catalog,
// create new items (admin), and safely decrement stock.
// 
// Core Mechanics:
// - Optimistic Concurrency Control (OCC): The Product entity contains a 'Version' column.
//   Any stock decrement operation MUST include a WHERE clause checking the version.
//   If zero rows are affected, it means a data race occurred and the operation is rejected.
package feature_product
