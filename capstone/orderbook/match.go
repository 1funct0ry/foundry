package orderbook

// TODO: Matching rules: price-time priority, the trade price is the maker
// price, a partly filled order keeps its place, a market order drops its
// remainder, and AMEND keeps the place only when the quantity goes down.
