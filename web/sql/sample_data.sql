-- 初始化假数据
-- 注意：此脚本应在创建表结构后运行

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 清空现有数据（可选）
-- TRUNCATE TABLE users;
-- TRUNCATE TABLE categories;
-- TRUNCATE TABLE resources;
-- TRUNCATE TABLE resource_stats;
-- TRUNCATE TABLE comments;
-- TRUNCATE TABLE favorites;

-- 插入用户数据
INSERT INTO `users` (`id`, `name`, `email`, `email_verified`, `email_verified_at`, `password_hash`, `avatar`, `bio`, `website`, `company`, `location`, `vip_level`, `vip_expiry`, `verified`, `status`, `last_login_at`, `last_login_ip`, `login_count`, `created_at`, `updated_at`) VALUES
(1, '管理员', 'admin@ziyuanba.com', 1, '2024-01-01 10:00:00', '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'https://api.dicebear.com/7.x/avataaars/svg?seed=admin', '系统管理员账户', 'https://ziyuanba.com', '资源吧', '北京', 'premium', '2025-12-31 23:59:59', 1, 'active', '2024-12-05 10:00:00', '127.0.0.1', 50, '2024-01-01 10:00:00', '2024-12-05 10:00:00'),
(2, '张三', 'zhangsan@example.com', 1, '2024-01-15 14:30:00', '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'https://api.dicebear.com/7.x/avataaars/svg?seed=zhangsan', '前端开发工程师，专注于React和Vue开发', 'https://zhangsan.dev', '腾讯', '深圳', 'basic', '2024-12-31 23:59:59', 1, 'active', '2024-12-04 16:20:00', '192.168.1.100', 25, '2024-01-15 14:30:00', '2024-12-04 16:20:00'),
(3, '李四', 'lisi@example.com', 1, '2024-02-01 09:15:00', '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'https://api.dicebear.com/7.x/avataaars/svg?seed=lisi', '后端开发工程师，熟悉Go、Java、Python', 'https://lisi.blog', '阿里巴巴', '杭州', 'premium', '2025-06-30 23:59:59', 1, 'active', '2024-12-03 11:45:00', '10.0.0.50', 32, '2024-02-01 09:15:00', '2024-12-03 11:45:00'),
(4, '王五', 'wangwu@example.com', 1, '2024-02-10 16:45:00', '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'https://api.dicebear.com/7.x/avataaars/svg?seed=wangwu', 'UI/UX设计师，热爱创意设计', 'https://wangwu.design', '字节跳动', '北京', 'none', NULL, 0, 'active', '2024-12-02 14:30:00', '172.16.0.10', 18, '2024-02-10 16:45:00', '2024-12-02 14:30:00'),
(5, '赵六', 'zhaoliu@example.com', 1, '2024-03-01 12:00:00', '$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'https://api.dicebear.com/7.x/avataaars/svg?seed=zhaoliu', '全栈开发工程师，喜欢分享技术文章', 'https://zhaoliu.tech', '美团', '上海', 'basic', '2024-12-15 23:59:59', 1, 'active', '2024-12-01 09:20:00', '203.0.113.5', 40, '2024-03-01 12:00:00', '2024-12-01 09:20:00');

-- 插入分类数据
INSERT INTO `categories` (`id`, `name`, `slug`, `description`, `icon`, `banner`, `color`, `level`, `parent_id`, `path`, `sort_order`, `resource_count`, `is_featured`, `status`, `seo_title`, `seo_description`, `seo_keywords`, `created_at`, `updated_at`) VALUES
(1, '前端开发', 'frontend', '前端开发相关资源，包括HTML、CSS、JavaScript、React、Vue等', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/html5/html5-original.svg', 'https://images.unsplash.com/photo-1461749280684-dccba630e2f6?w=1200&h=400&fit=crop', '#3B82F6', 1, NULL, '/frontend', 1, 0, 1, 'active', '前端开发资源 - 资源吧', '提供最新的前端开发资源，包括框架、工具、教程等', 'HTML,CSS,JavaScript,React,Vue,前端开发', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(2, 'JavaScript', 'javascript', 'JavaScript相关资源和工具', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/javascript/javascript-original.svg', NULL, '#F59E0B', 2, 1, '/frontend/javascript', 1, 0, 1, 'active', 'JavaScript资源 - 资源吧', 'JavaScript开发资源，包括库、框架、工具等', 'JavaScript,JS,前端,开发', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(3, 'React', 'react', 'React框架相关资源', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/react/react-original.svg', NULL, '#06B6D4', 2, 1, '/frontend/react', 2, 0, 1, 'active', 'React资源 - 资源吧', 'React开发资源，组件库、工具、教程等', 'React,前端框架,组件', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(4, 'Vue.js', 'vue', 'Vue.js框架相关资源', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/vuejs/vuejs-original.svg', NULL, '#10B981', 2, 1, '/frontend/vue', 3, 0, 1, 'active', 'Vue.js资源 - 资源吧', 'Vue.js开发资源，组件库、插件、工具等', 'Vue,Vue.js,前端框架', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(5, '后端开发', 'backend', '后端开发相关资源，包括各种编程语言和框架', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/nodejs/nodejs-original.svg', 'https://images.unsplash.com/photo-1558494949-ef010cbdcc31?w=1200&h=400&fit=crop', '#8B5CF6', 1, NULL, '/backend', 2, 0, 1, 'active', '后端开发资源 - 资源吧', '后端开发资源，包括API、数据库、服务器等', '后端开发,API,数据库,服务器', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(6, 'Go语言', 'golang', 'Go语言开发资源', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/go/go-original.svg', NULL, '#06B6D4', 2, 5, '/backend/golang', 1, 0, 1, 'active', 'Go语言资源 - 资源吧', 'Go语言开发资源，框架、工具、库等', 'Go,Golang,后端开发', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(7, 'Python', 'python', 'Python开发资源', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/python/python-original.svg', NULL, '#F59E0B', 2, 5, '/backend/python', 2, 0, 1, 'active', 'Python资源 - 资源吧', 'Python开发资源，框架、库、工具等', 'Python,后端开发,机器学习', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(8, '移动开发', 'mobile', '移动应用开发资源', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/android/android-original.svg', 'https://images.unsplash.com/photo-1512941937669-90a1b58e7e9c?w=1200&h=400&fit=crop', '#EF4444', 1, NULL, '/mobile', 3, 0, 1, 'active', '移动开发资源 - 资源吧', '移动应用开发资源，iOS、Android、跨平台等', '移动开发,iOS,Android,React Native,Flutter', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(9, '设计资源', 'design', '设计相关资源，包括UI/UX、图标、字体等', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/figma/figma-original.svg', 'https://images.unsplash.com/photo-1561070791-2526d30994b5?w=1200&h=400&fit=crop', '#EC4899', 1, NULL, '/design', 4, 0, 1, 'active', '设计资源 - 资源吧', '设计资源，UI组件、图标、字体、模板等', '设计,UI,UX,图标,字体,模板', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
(10, '工具软件', 'tools', '开发工具和实用软件', 'https://cdn.jsdelivr.net/gh/devicons/devicon/icons/vscode/vscode-original.svg', 'https://images.unsplash.com/photo-1504639725590-34d0984388bd?w=1200&h=400&fit=crop', '#6B7280', 1, NULL, '/tools', 5, 0, 1, 'active', '工具软件 - 资源吧', '开发工具、实用软件、插件等', '工具,软件,插件,开发工具', '2024-01-01 10:00:00', '2024-01-01 10:00:00');

-- 插入资源数据
INSERT INTO `resources` (`id`, `title`, `description`, `content`, `type`, `category_id`, `thumbnail`, `gallery`, `price`, `original_price`, `currency`, `file_size`, `download_url`, `preview_url`, `author_id`, `specifications`, `requirements`, `tags`, `featured`, `status`, `visibility`, `download_limit`, `license_type`, `version`, `language`, `seo_title`, `seo_description`, `seo_keywords`, `published_at`, `created_at`, `updated_at`) VALUES
(1, 'React Admin Dashboard', '基于React和Ant Design的现代化管理后台模板', '这是一个功能完整的React管理后台模板，采用最新的React 18和Ant Design 5构建。包含用户管理、权限控制、数据可视化等功能模块。\n\n## 主要特性\n- 🚀 基于React 18 + TypeScript\n- 🎨 使用Ant Design 5组件库\n- 📊 集成ECharts图表库\n- 🔐 完整的权限管理系统\n- 📱 响应式设计，支持移动端\n- 🌍 国际化支持\n- 🎯 TypeScript支持\n\n## 技术栈\n- React 18\n- TypeScript\n- Ant Design 5\n- React Router 6\n- Redux Toolkit\n- ECharts\n- Axios\n\n## 快速开始\n```bash\nnpm install\nnpm start\n```', 'software', 3, 'https://images.unsplash.com/photo-1551650975-87deedd944c3?w=800&h=600&fit=crop', '["https://images.unsplash.com/photo-1551650975-87deedd944c3?w=800&h=600&fit=crop", "https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=800&h=600&fit=crop"]', 99.00, 199.00, 'CNY', 15728640, 'https://github.com/example/react-admin', 'https://demo.react-admin.com', 2, '{"framework": "React 18", "ui": "Ant Design 5", "language": "TypeScript", "build": "Vite"}', '{"node": ">=16.0.0", "npm": ">=8.0.0", "browser": "Chrome 90+, Firefox 88+, Safari 14+"}', '["React", "Admin", "Dashboard", "Ant Design", "TypeScript"]', 1, 'published', 'public', 100, 'MIT', '2.1.0', 'zh-CN', 'React Admin Dashboard - 现代化管理后台模板', '基于React 18和Ant Design 5的现代化管理后台模板，功能完整，开箱即用', 'React,Admin,Dashboard,管理后台,Ant Design', '2024-01-15 10:00:00', '2024-01-15 10:00:00', '2024-12-05 10:00:00'),

(2, 'Vue3 组件库', '基于Vue3和TypeScript的企业级组件库', '一个功能丰富的Vue3组件库，提供50+高质量组件，支持按需加载，完善的TypeScript支持。\n\n## 组件列表\n### 基础组件\n- Button 按钮\n- Icon 图标\n- Layout 布局\n- Grid 栅格\n\n### 表单组件\n- Input 输入框\n- Select 选择器\n- DatePicker 日期选择器\n- Upload 上传\n\n### 数据展示\n- Table 表格\n- Pagination 分页\n- Tree 树形控件\n- Chart 图表\n\n### 反馈组件\n- Message 消息提示\n- Modal 对话框\n- Drawer 抽屉\n- Loading 加载\n\n## 特性\n- 🎯 基于Vue3 Composition API\n- 📦 支持按需加载\n- 🎨 可定制主题\n- 📱 移动端适配\n- 🌍 国际化支持\n- 📖 完善的文档', 'software', 4, 'https://images.unsplash.com/photo-1555066931-4365d14bab8c?w=800&h=600&fit=crop', '["https://images.unsplash.com/photo-1555066931-4365d14bab8c?w=800&h=600&fit=crop"]', 149.00, 299.00, 'CNY', 8388608, 'https://github.com/example/vue3-components', 'https://vue3-components.demo.com', 3, '{"framework": "Vue 3", "language": "TypeScript", "build": "Vite", "components": "50+"}', '{"vue": ">=3.2.0", "node": ">=16.0.0", "npm": ">=8.0.0"}', '["Vue3", "Components", "TypeScript", "UI Library"]', 1, 'published', 'public', 50, 'MIT', '1.5.2', 'zh-CN', 'Vue3 组件库 - 企业级UI组件库', '基于Vue3和TypeScript的企业级组件库，50+高质量组件', 'Vue3,组件库,TypeScript,UI Library', '2024-02-01 14:30:00', '2024-02-01 14:30:00', '2024-12-04 14:30:00'),

(3, 'Go微服务框架', '基于Go语言的高性能微服务框架', '一个轻量级、高性能的Go微服务框架，内置服务发现、负载均衡、熔断器等功能。\n\n## 核心特性\n- 🚀 高性能HTTP服务器\n- 🔍 内置服务发现\n- ⚖️ 多种负载均衡算法\n- 🛡️ 熔断器保护\n- 📊 链路追踪\n- 🔐 JWT认证\n- 📝 结构化日志\n- 🐳 Docker支持\n\n## 架构设计\n```\n┌─────────────┐    ┌─────────────┐    ┌─────────────┐\n│   Gateway   │───▶│   Service   │───▶│  Database   │\n└─────────────┘    └─────────────┘    └─────────────┘\n       │                   │                   │\n       ▼                   ▼                   ▼\n┌─────────────┐    ┌─────────────┐    ┌─────────────┐\n│   Registry  │    │    Cache    │    │   Message   │\n└─────────────┘    └─────────────┘    └─────────────┘\n```\n\n## 快速开始\n```go\npackage main\n\nimport (\n    "github.com/example/go-micro"\n)\n\nfunc main() {\n    service := micro.NewService(\n        micro.Name("user.service"),\n        micro.Version("1.0.0"),\n    )\n    \n    service.Init()\n    service.Run()\n}\n```', 'software', 6, 'https://images.unsplash.com/photo-1516321318423-f06f85e504b3?w=800&h=600&fit=crop', '["https://images.unsplash.com/photo-1516321318423-f06f85e504b3?w=800&h=600&fit=crop"]', 299.00, 599.00, 'CNY', 25165824, 'https://github.com/example/go-micro', 'https://go-micro.demo.com', 3, '{"language": "Go", "architecture": "Microservice", "protocol": "HTTP/gRPC", "registry": "Consul/Etcd"}', '{"go": ">=1.19", "docker": ">=20.0", "kubernetes": ">=1.20"}', '["Go", "Microservice", "Framework", "High Performance"]', 1, 'published', 'public', 30, 'Apache-2.0', '2.3.1', 'zh-CN', 'Go微服务框架 - 高性能微服务解决方案', '基于Go语言的高性能微服务框架，内置服务发现、负载均衡等功能', 'Go,微服务,框架,高性能,服务发现', '2024-02-15 09:00:00', '2024-02-15 09:00:00', '2024-12-03 09:00:00'),

(4, 'Python数据分析工具包', '专业的Python数据分析和可视化工具包', '一个功能强大的Python数据分析工具包，集成了数据清洗、统计分析、机器学习和可视化功能。\n\n## 主要功能\n### 数据处理\n- 数据导入导出（CSV、Excel、JSON、SQL）\n- 数据清洗和预处理\n- 缺失值处理\n- 异常值检测\n\n### 统计分析\n- 描述性统计\n- 假设检验\n- 相关性分析\n- 回归分析\n\n### 机器学习\n- 分类算法\n- 回归算法\n- 聚类算法\n- 特征工程\n\n### 数据可视化\n- 静态图表（Matplotlib、Seaborn）\n- 交互式图表（Plotly、Bokeh）\n- 地理可视化\n- 仪表板\n\n## 使用示例\n```python\nimport datatools as dt\n\n# 加载数据\ndf = dt.load_data("data.csv")\n\n# 数据清洗\ndf_clean = dt.clean_data(df)\n\n# 统计分析\nstats = dt.describe(df_clean)\n\n# 可视化\ndt.plot.histogram(df_clean, "column_name")\ndt.plot.correlation_matrix(df_clean)\n```', 'software', 7, 'https://images.unsplash.com/photo-1551288049-bebda4e38f71?w=800&h=600&fit=crop', '["https://images.unsplash.com/photo-1551288049-bebda4e38f71?w=800&h=600&fit=crop"]', 199.00, 399.00, 'CNY', 52428800, 'https://github.com/example/python-datatools', 'https://datatools.demo.com', 3, '{"language": "Python", "dependencies": "pandas, numpy, scikit-learn", "visualization": "matplotlib, plotly", "format": "Jupyter Notebook"}', '{"python": ">=3.8", "pandas": ">=1.3.0", "numpy": ">=1.21.0", "scikit-learn": ">=1.0.0"}', '["Python", "Data Analysis", "Machine Learning", "Visualization"]', 1, 'published', 'public', 20, 'BSD-3-Clause', '3.2.0', 'zh-CN', 'Python数据分析工具包 - 专业数据分析解决方案', 'Python数据分析工具包，集成数据清洗、统计分析、机器学习功能', 'Python,数据分析,机器学习,可视化,统计', '2024-03-01 11:00:00', '2024-03-01 11:00:00', '2024-12-02 11:00:00'),

(5, 'UI设计系统', '现代化的UI设计系统和组件库', '一套完整的UI设计系统，包含设计规范、组件库、图标库和设计工具。适用于Web和移动端产品设计。\n\n## 设计系统包含\n### 设计基础\n- 色彩系统\n- 字体规范\n- 间距系统\n- 圆角规范\n- 阴影系统\n\n### 组件库\n- 基础组件（按钮、输入框、卡片等）\n- 导航组件（菜单、面包屑、分页等）\n- 表单组件（表单、验证、上传等）\n- 反馈组件（提示、对话框、加载等）\n- 数据展示（表格、图表、时间轴等）\n\n### 图标库\n- 线性图标 500+\n- 填充图标 300+\n- 品牌图标 100+\n- 自定义图标工具\n\n### 设计工具\n- Figma组件库\n- Sketch组件库\n- Adobe XD组件库\n- 设计规范文档\n\n## 特色功能\n- 🎨 完整的设计系统\n- 📱 响应式设计\n- 🌙 深色模式支持\n- 🎯 无障碍设计\n- 🔧 可定制主题\n- 📖 详细的使用文档', 'file', 9, 'https://images.unsplash.com/photo-1558655146-d09347e92766?w=800&h=600&fit=crop', '["https://images.unsplash.com/photo-1558655146-d09347e92766?w=800&h=600&fit=crop", "https://images.unsplash.com/photo-1586717791821-3f44a563fa4c?w=800&h=600&fit=crop"]', 399.00, 799.00, 'CNY', 104857600, 'https://files.example.com/ui-design-system.zip', 'https://ui-system.demo.com', 4, '{"format": "Figma, Sketch, XD", "components": "100+", "icons": "900+", "documentation": "Complete"}', '{"figma": "Latest", "sketch": ">=70", "adobe_xd": "Latest"}', '["UI Design", "Design System", "Components", "Icons", "Figma"]', 1, 'published', 'public', 10, 'Commercial', '4.0.0', 'zh-CN', 'UI设计系统 - 现代化设计解决方案', '完整的UI设计系统，包含组件库、图标库和设计工具', 'UI设计,设计系统,组件库,图标,Figma', '2024-03-15 16:00:00', '2024-03-15 16:00:00', '2024-12-01 16:00:00'),

(6, 'JavaScript工具函数库', '常用的JavaScript工具函数集合', '一个轻量级的JavaScript工具函数库，提供常用的工具函数，支持Tree Shaking，无依赖。\n\n## 功能模块\n### 数组操作\n```javascript\n// 数组去重\nunique([1, 2, 2, 3]) // [1, 2, 3]\n\n// 数组分组\ngroupBy(users, "role") // { admin: [...], user: [...] }\n\n// 数组排序\nsortBy(users, "age") // 按年龄排序\n```\n\n### 对象操作\n```javascript\n// 深拷贝\nconst copy = deepClone(obj)\n\n// 对象合并\nconst merged = merge(obj1, obj2)\n\n// 获取嵌套属性\nconst value = get(obj, "user.profile.name")\n```\n\n### 字符串处理\n```javascript\n// 驼峰转换\ncamelCase("hello-world") // "helloWorld"\n\n// 字符串截取\ntruncate("long text", 10) // "long te..."\n\n// 模板替换\ntemplate("Hello {name}", { name: "World" }) // "Hello World"\n```\n\n### 日期处理\n```javascript\n// 格式化日期\nformatDate(new Date(), "YYYY-MM-DD") // "2024-12-05"\n\n// 相对时间\nrelativeTime(date) // "2 hours ago"\n\n// 日期计算\naddDays(new Date(), 7) // 7天后\n```\n\n### 验证函数\n```javascript\n// 邮箱验证\nisEmail("test@example.com") // true\n\n// 手机号验证\nisPhone("13800138000") // true\n\n// URL验证\nisURL("https://example.com") // true\n```\n\n## 特性\n- 📦 轻量级，gzip后仅5KB\n- 🌳 支持Tree Shaking\n- 🚫 零依赖\n- 📖 完整的TypeScript支持\n- ✅ 100%测试覆盖率', 'software', 2, 'https://images.unsplash.com/photo-1627398242454-45a1465c2479?w=800&h=600&fit=crop', '["https://images.unsplash.com/photo-1627398242454-45a1465c2479?w=800&h=600&fit=crop"]', 49.00, 99.00, 'CNY', 1048576, 'https://github.com/example/js-utils', 'https://js-utils.demo.com', 2, '{"language": "JavaScript", "typescript": "Yes", "size": "5KB gzipped", "functions": "100+"}', '{"browser": "ES2015+", "node": ">=12.0.0"}', '["JavaScript", "Utils", "Functions", "TypeScript", "Lightweight"]', 0, 'published', 'public', 200, 'MIT', '1.8.3', 'zh-CN', 'JavaScript工具函数库 - 轻量级工具集', 'JavaScript工具函数库，提供100+常用函数，支持TypeScript', 'JavaScript,工具函数,TypeScript,轻量级,实用工具', '2024-04-01 10:30:00', '2024-04-01 10:30:00', '2024-11-30 10:30:00');

-- 插入资源统计数据
INSERT INTO `resource_stats` (`resource_id`, `downloads`, `views`, `unique_views`, `rating`, `review_count`, `favorite_count`, `share_count`, `revenue`, `conversion_rate`, `bounce_rate`, `average_view_duration`, `last_downloaded_at`, `last_viewed_at`, `trending_score`, `updated_at`) VALUES
(1, 1250, 8500, 6200, 4.7, 85, 320, 45, 123750.00, 14.71, 25.30, 180, '2024-12-05 09:30:00', '2024-12-05 10:15:00', 92.5, '2024-12-05 10:15:00'),
(2, 890, 6800, 4900, 4.5, 67, 280, 32, 132610.00, 13.09, 28.50, 165, '2024-12-04 16:45:00', '2024-12-05 09:20:00', 87.3, '2024-12-05 09:20:00'),
(3, 450, 3200, 2800, 4.8, 38, 150, 18, 134550.00, 14.06, 22.10, 220, '2024-12-03 14:20:00', '2024-12-05 08:45:00', 89.7, '2024-12-05 08:45:00'),
(4, 320, 2800, 2200, 4.6, 28, 120, 15, 63680.00, 11.43, 30.20, 195, '2024-12-02 11:30:00', '2024-12-04 17:30:00', 84.2, '2024-12-04 17:30:00'),
(5, 180, 1500, 1200, 4.9, 15, 85, 8, 71820.00, 12.00, 18.50, 240, '2024-12-01 15:20:00', '2024-12-04 14:10:00', 91.8, '2024-12-04 14:10:00'),
(6, 2100, 12000, 8500, 4.4, 156, 450, 78, 102900.00, 17.50, 32.80, 120, '2024-12-05 08:15:00', '2024-12-05 10:30:00', 88.9, '2024-12-05 10:30:00');

-- 插入评论数据
INSERT INTO `comments` (`id`, `resource_id`, `user_id`, `parent_id`, `content`, `rating`, `likes`, `dislikes`, `reply_count`, `helpful_count`, `status`, `is_verified_purchase`, `is_featured`, `is_edited`, `ip_address`, `created_at`, `updated_at`) VALUES
(1, 1, 2, NULL, '这个React管理后台模板真的很棒！代码结构清晰，文档详细，节省了我很多开发时间。特别是权限管理模块，设计得很合理。', 5, 12, 0, 2, 8, 'active', 1, 1, 0, '192.168.1.100', '2024-01-20 14:30:00', '2024-01-20 14:30:00'),
(2, 1, 3, 1, '同意楼主的观点，我也在用这个模板。TypeScript支持很好，类型定义很完整。', NULL, 5, 0, 0, 3, 'active', 1, 0, 0, '10.0.0.50', '2024-01-21 09:15:00', '2024-01-21 09:15:00'),
(3, 1, 4, 1, '界面设计很现代，响应式做得也不错。推荐给需要快速搭建后台的朋友。', NULL, 3, 0, 0, 2, 'active', 0, 0, 0, '172.16.0.10', '2024-01-22 16:45:00', '2024-01-22 16:45:00'),
(4, 2, 3, NULL, 'Vue3组件库质量很高，每个组件都经过精心设计。API设计简洁易用，文档也很完善。', 5, 8, 0, 1, 6, 'active', 1, 1, 0, '10.0.0.50', '2024-02-05 11:20:00', '2024-02-05 11:20:00'),
(5, 2, 5, 4, '确实不错，我们团队已经在项目中使用了。按需加载功能很实用，打包体积控制得很好。', NULL, 4, 0, 0, 4, 'active', 1, 0, 0, '203.0.113.5', '2024-02-06 15:30:00', '2024-02-06 15:30:00'),
(6, 3, 2, NULL, 'Go微服务框架性能确实很好，我们在生产环境中使用，稳定性不错。服务发现和负载均衡功能很实用。', 5, 15, 1, 0, 10, 'active', 1, 1, 0, '192.168.1.100', '2024-02-20 10:45:00', '2024-02-20 10:45:00'),
(7, 4, 4, NULL, 'Python数据分析工具包功能很全面，可视化效果很棒。对于数据科学工作者来说是个不错的选择。', 4, 6, 0, 0, 4, 'active', 1, 0, 0, '172.16.0.10', '2024-03-10 13:20:00', '2024-03-10 13:20:00'),
(8, 5, 5, NULL, 'UI设计系统非常专业，组件设计精美，规范详细。对设计师和前端开发者都很有帮助。', 5, 10, 0, 0, 7, 'active', 1, 1, 0, '203.0.113.5', '2024-03-25 17:15:00', '2024-03-25 17:15:00'),
(9, 6, 1, NULL, 'JavaScript工具函数库很实用，函数覆盖面广，代码质量高。TypeScript支持很好，推荐使用。', 4, 18, 2, 1, 12, 'active', 1, 0, 0, '127.0.0.1', '2024-04-10 09:30:00', '2024-04-10 09:30:00'),
(10, 6, 3, 9, '同意，这个工具库确实很轻量级，而且零依赖，很适合在项目中使用。', NULL, 7, 0, 0, 5, 'active', 0, 0, 0, '10.0.0.50', '2024-04-11 14:20:00', '2024-04-11 14:20:00');

-- 插入收藏夹数据
INSERT INTO `favorite_folders` (`id`, `user_id`, `name`, `description`, `color`, `is_default`, `is_public`, `sort_order`, `resource_count`, `created_at`, `updated_at`) VALUES
(1, 2, '默认收藏夹', '默认收藏夹', '#6B7280', 1, 0, 0, 0, '2024-01-15 14:30:00', '2024-01-15 14:30:00'),
(2, 2, '前端开发', '前端开发相关资源', '#3B82F6', 0, 1, 1, 0, '2024-01-16 10:00:00', '2024-01-16 10:00:00'),
(3, 3, '默认收藏夹', '默认收藏夹', '#6B7280', 1, 0, 0, 0, '2024-02-01 09:15:00', '2024-02-01 09:15:00'),
(4, 3, '后端框架', '后端开发框架收藏', '#8B5CF6', 0, 0, 1, 0, '2024-02-02 11:30:00', '2024-02-02 11:30:00'),
(5, 4, '默认收藏夹', '默认收藏夹', '#6B7280', 1, 0, 0, 0, '2024-02-10 16:45:00', '2024-02-10 16:45:00'),
(6, 4, '设计资源', 'UI/UX设计相关资源', '#EC4899', 0, 1, 1, 0, '2024-02-11 09:20:00', '2024-02-11 09:20:00'),
(7, 5, '默认收藏夹', '默认收藏夹', '#6B7280', 1, 0, 0, 0, '2024-03-01 12:00:00', '2024-03-01 12:00:00');

-- 插入收藏数据
INSERT INTO `favorites` (`id`, `user_id`, `resource_id`, `folder_id`, `notes`, `tags`, `is_private`, `sort_order`, `favorited_at`, `updated_at`) VALUES
(1, 2, 1, 2, '很好用的React后台模板，准备在下个项目中使用', '["React", "Admin", "Template"]', 0, 1, '2024-01-20 15:00:00', '2024-01-20 15:00:00'),
(2, 2, 6, 2, 'JavaScript工具函数很实用', '["JavaScript", "Utils"]', 0, 2, '2024-04-10 10:00:00', '2024-04-10 10:00:00'),
(3, 3, 2, 3, 'Vue3组件库质量不错', '["Vue3", "Components"]', 1, 1, '2024-02-05 12:00:00', '2024-02-05 12:00:00'),
(4, 3, 3, 4, '微服务框架，值得学习', '["Go", "Microservice"]', 0, 1, '2024-02-20 11:00:00', '2024-02-20 11:00:00'),
(5, 4, 5, 6, '设计系统很完整，参考价值很高', '["Design", "UI System"]', 0, 1, '2024-03-25 18:00:00', '2024-03-25 18:00:00'),
(6, 5, 4, 7, 'Python数据分析工具', '["Python", "Data Analysis"]', 1, 1, '2024-03-10 14:00:00', '2024-03-10 14:00:00');

-- 更新分类资源数量
UPDATE `categories` SET `resource_count` = (
    SELECT COUNT(*) FROM `resources` WHERE `category_id` = `categories`.`id` AND `status` = 'published'
);

-- 更新收藏夹资源数量
UPDATE `favorite_folders` SET `resource_count` = (
    SELECT COUNT(*) FROM `favorites` WHERE `folder_id` = `favorite_folders`.`id`
);

-- 插入用户统计数据
INSERT INTO `user_stats` (`user_id`, `purchased_resources`, `download_count`, `favorite_count`, `total_spent`, `comment_count`, `avg_rating_given`, `profile_views`, `last_purchase_at`, `last_download_at`, `member_days`, `updated_at`) VALUES
(1, 0, 0, 0, 0.00, 1, 4.0, 150, NULL, NULL, 338, '2024-12-05 10:00:00'),
(2, 2, 15, 2, 148.00, 2, 5.0, 85, '2024-04-10 10:00:00', '2024-04-10 11:30:00', 324, '2024-12-05 10:00:00'),
(3, 3, 25, 2, 547.00, 3, 4.8, 120, '2024-02-20 11:00:00', '2024-02-20 12:15:00', 308, '2024-12-05 10:00:00'),
(4, 1, 8, 1, 399.00, 2, 4.5, 65, '2024-03-25 18:00:00', '2024-03-25 19:20:00', 298, '2024-12-05 10:00:00'),
(5, 1, 12, 1, 199.00, 2, 4.7, 95, '2024-03-10 14:00:00', '2024-03-10 15:45:00', 279, '2024-12-05 10:00:00');

-- 插入系统配置
INSERT INTO `system_configs` (`id`, `value`, `description`, `type`, `category`, `is_public`, `is_encrypted`, `validation_rule`, `default_value`, `created_at`, `updated_at`) VALUES
('site_name', '资源吧', '网站名称', 'string', 'general', 1, 0, 'required|max:50', '资源吧', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('site_description', '专业的开发资源分享平台', '网站描述', 'string', 'general', 1, 0, 'max:200', '', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('site_keywords', '开发资源,源码下载,工具软件,设计素材', '网站关键词', 'string', 'seo', 1, 0, 'max:500', '', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('user_registration_enabled', 'true', '是否允许用户注册', 'boolean', 'user', 0, 0, 'boolean', 'true', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('email_verification_required', 'true', '是否需要邮箱验证', 'boolean', 'user', 0, 0, 'boolean', 'true', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('max_upload_size', '104857600', '最大上传文件大小（字节）', 'integer', 'upload', 0, 0, 'integer|min:1', '104857600', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('allowed_file_types', '["zip","rar","7z","tar","gz","pdf","doc","docx","xls","xlsx","ppt","pptx","jpg","jpeg","png","gif","svg","mp4","avi","mov"]', '允许上传的文件类型', 'json', 'upload', 0, 0, 'json', '[]', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('default_currency', 'CNY', '默认货币', 'string', 'payment', 0, 0, 'in:CNY,USD,EUR', 'CNY', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('vip_basic_price', '99.00', 'VIP基础版价格', 'float', 'payment', 1, 0, 'numeric|min:0', '99.00', '2024-01-01 10:00:00', '2024-01-01 10:00:00'),
('vip_premium_price', '199.00', 'VIP高级版价格', 'float', 'payment', 1, 0, 'numeric|min:0', '199.00', '2024-01-01 10:00:00', '2024-01-01 10:00:00');

SET FOREIGN_KEY_CHECKS = 1;

-- 完成初始化
SELECT '初始化假数据完成！' as message;
SELECT CONCAT('用户数量: ', COUNT(*)) as users_count FROM users;
SELECT CONCAT('分类数量: ', COUNT(*)) as categories_count FROM categories;
SELECT CONCAT('资源数量: ', COUNT(*)) as resources_count FROM resources;
SELECT CONCAT('评论数量: ', COUNT(*)) as comments_count FROM comments;
SELECT CONCAT('收藏数量: ', COUNT(*)) as favorites_count FROM favorites;
