<template>
  <div class="error-page">
    <div class="error-content">
      <h1>404</h1>
      <p>页面未找到</p>
      <router-link to="/" class="back-home">返回首页</router-link>
    </div>
  </div>
</template>

<style scoped>
.error-page {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.error-content {
  text-align: center;
}

.error-content h1 {
  font-size: 120px;
  font-weight: 700;
  color: #667eea;
  margin-bottom: 16px;
}

.error-content p {
  font-size: 24px;
  color: #666;
  margin-bottom: 32px;
}

.back-home {
  display: inline-block;
  padding: 12px 32px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #fff;
  text-decoration: none;
  border-radius: 8px;
  font-size: 16px;
  transition: opacity 0.3s;
}

.back-home:hover {
  opacity: 0.9;
}
</style>
