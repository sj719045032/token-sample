# 操作指南

## 详细运行步骤

```bash
# 更新子模块
git submodule update --init --recursive

# 初始化 ansible collection
cd fabric-x-ansible-collection
make install

# 安装依赖
cd token-sample
make install-prerequisites
python3 -m pip install -r ansible/requirements.txt

# 运行
make setup
make start
```

## 删除网络

```bash
make teardown && make stop && make clean 
make clean-app && make clean-data
```

## 启动网络

```bash
make setup

make start
# 等价于
make start-fabric
make create-namespace
make start-app
```

## 改动 App 代码之后的运行步骤

```bash
# build new version
make build-app

# restart
make restart-app

# one command
make build-app && make restart-app
```