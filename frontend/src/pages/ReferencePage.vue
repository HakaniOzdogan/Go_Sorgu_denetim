<script setup>
// Statik bir öğrenim sayfası — hiç backend çağrısı yapmıyor, sadece
// SQL Runner'da denenebilecek örneklerle temel PostgreSQL komutlarını anlatıyor.
const sections = [
  {
    title: 'SELECT — Veri okuma',
    description: 'Bir tablodan satır çekmenin temel yolu.',
    examples: [
      'SELECT * FROM products',
      'SELECT name, price FROM products',
      "SELECT * FROM products WHERE price > 500",
    ],
  },
  {
    title: 'WHERE — Filtreleme',
    description: 'Sadece belirli koşulu sağlayan satırları döndürür.',
    examples: [
      'SELECT * FROM products WHERE stock < 20',
      "SELECT * FROM orders WHERE order_status = 'pending'",
      'SELECT * FROM products WHERE price BETWEEN 100 AND 1000',
    ],
  },
  {
    title: 'ORDER BY — Sıralama',
    description: 'Sonuçları bir kolona göre artan (ASC) ya da azalan (DESC) sıralar.',
    examples: [
      'SELECT * FROM products ORDER BY price ASC',
      'SELECT * FROM products ORDER BY stock DESC',
    ],
  },
  {
    title: 'LIMIT — Satır sayısını kısıtlama',
    description: 'Sonuç kümesindeki satır sayısını sınırlar; büyük tablolarda performans için önemlidir.',
    examples: ['SELECT * FROM products ORDER BY price DESC LIMIT 3'],
  },
  {
    title: 'INSERT — Yeni satır ekleme',
    description: 'Bir tabloya yeni bir kayıt ekler. Kolon isimleri ile değerlerin sırası eşleşmelidir.',
    examples: [
      "INSERT INTO products (name, price, stock) VALUES ('Hoparlör', 349.90, 12)",
    ],
  },
  {
    title: 'UPDATE — Mevcut satırı güncelleme',
    description: 'DİKKAT: WHERE olmadan bir UPDATE, tablodaki TÜM satırları günceller. Her zaman WHERE ile kapsamı daralt.',
    examples: [
      'UPDATE products SET stock = 30 WHERE id = 1',
      'UPDATE products SET price = price * 1.10 WHERE stock < 15',
    ],
  },
  {
    title: 'DELETE — Satır silme',
    description: 'DİKKAT: WHERE olmadan bir DELETE, tablodaki TÜM satırları siler.',
    examples: ["DELETE FROM orders WHERE order_status = 'pending'"],
  },
  {
    title: 'JOIN — Tabloları birleştirme',
    description: 'İki tabloyu ortak bir kolon üzerinden birleştirir. products ve orders arasındaki ilişki product_id üzerinden kurulur.',
    examples: [
      'SELECT orders.id, products.name, orders.quantity FROM orders JOIN products ON orders.product_id = products.id',
    ],
  },
  {
    title: 'GROUP BY — Gruplama ve toplama',
    description: 'Satırları bir kolona göre gruplayıp COUNT/SUM/AVG gibi toplama fonksiyonları uygular.',
    examples: [
      'SELECT order_status, COUNT(*) FROM orders GROUP BY order_status',
      'SELECT product_id, SUM(quantity) FROM orders GROUP BY product_id',
    ],
  },
]
</script>

<template>
  <div class="reference-page">
    <h1>PostgreSQL Komut Rehberi</h1>
    <p class="hint">
      Aşağıdaki örnekleri <RouterLink to="/sql-runner">SQL Runner</RouterLink>'a kopyalayıp
      <code>products</code>/<code>orders</code> tabloları üzerinde deneyebilirsin.
    </p>

    <section v-for="section in sections" :key="section.title" class="command-section">
      <h2>{{ section.title }}</h2>
      <p>{{ section.description }}</p>
      <pre v-for="example in section.examples" :key="example"><code>{{ example }}</code></pre>
    </section>
  </div>
</template>

<style scoped>
.reference-page {
  max-width: 800px;
  margin: 2rem auto;
  padding: 0 1rem 3rem;
}

.hint {
  color: #555;
  margin-bottom: 2rem;
}

.command-section {
  margin-bottom: 2rem;
  padding-bottom: 1.5rem;
  border-bottom: 1px solid #eee;
}

.command-section h2 {
  font-size: 1.2rem;
}

.command-section p {
  color: #555;
  margin-bottom: 0.75rem;
}

pre {
  background: #f4f3ec;
  padding: 0.6rem 0.9rem;
  border-radius: 4px;
  overflow-x: auto;
  margin: 0 0 0.5rem;
}

pre code {
  background: none;
  padding: 0;
  font-size: 0.85rem;
}
</style>
