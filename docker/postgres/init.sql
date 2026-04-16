USE estoque_db;
CREATE TABLE IF NOT EXISTS produtos  (
  codigo  SERIAL PRIMARY KEY
  descricao VARCHAR(255) NOT NULL,
  saldo  INT NOT NULL,
);  

USE faturamento_db;
CREATE TABLE IF NOT EXISTS notas_fiscais (
  codigo SERIAL PRIMARY KEY,
  status VARCHAR(255) NOT NULL DEFAULT 'ABERTA' CHECK (status IN ('ABERTA', 'FECHADA')),
  data_emissao DATE NOT NULL DEFAULT CURRENT_DATE,

);

CREATE TABLE IF NOT EXISTS itens_notas_fiscais (
  codigo SERIAL PRIMARY KEY,
  nota_fiscal_codigo INT NOT NULL REFERENCES notas_fiscais(codigo),
  produto_codigo INT NOT NULL REFERENCES produtos(codigo),
  nome VARCHAR(255) NOT NULL,
  quantidade INT NOT NULL,
  valor_unitario DECIMAL(10, 2) NOT NULL,
  valor_total DECIMAL(10, 2) NOT NULL,
);


