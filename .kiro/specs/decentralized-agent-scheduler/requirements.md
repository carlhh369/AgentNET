# 需求文档

## 简介

去中心化AI Agent调度平台是一个分布式系统，能够智能地将用户任务分配给去中心化网络中的Agent执行器（Worker）。该平台通过编排器（Orchestrator）管理Worker的能力和状态，使用调度算法实现任务的最优分配，并记录执行历史用于未来的评价和收益分配。

## 术语表

- **Worker**: 在去中心化网络中运行的Agent执行器，负责执行分配的任务
- **Orchestrator**: 中央编排器，负责管理Worker注册、维护Worker状态、执行任务调度和结果汇总，部署在云服务上
- **Client**: 客户端，用户通过它提交任务请求
- **Task**: 任务，包括用户请求任务和定时任务，基于任务模版创建
- **Task Template**: 任务模版，定义任务的需求标签、Worker冗余、任务流程、错误处理方式等配置
- **Workflow**: 工作流，包含多个有依赖关系的子任务的复杂任务
- **Subtask**: 子任务，工作流中的单个执行单元
- **Capability Matcher**: 能力匹配器，用于判断Worker能力是否适配任务需求的组件
- **Scheduler**: 调度器，根据Worker能力和状态分配任务的算法组件
- **Work Record**: 工作记录，记录Worker执行任务的历史数据
- **Worker SDK**: 软件开发工具包，开发者用于实现定制化Worker并加入网络
- **Task ID**: 任务编号，用户提交任务后返回的唯一标识符

## 需求

### 需求 1: Worker注册与连接管理

**用户故事:** 作为Worker运营者，我希望Worker能够注册到Orchestrator并保持连接，以便接收和执行任务。

#### 验收标准

1. WHEN Worker首次启动时，THE Orchestrator SHALL接受Worker的注册请求并存储Worker的标识信息和账户信息
2. WHEN Worker注册成功后，THE Orchestrator SHALL返回注册凭证给Worker
3. WHEN Worker使用注册凭证连接时，THE Orchestrator SHALL建立与Worker的持久连接
4. WHEN Worker连接断开时，THE Orchestrator SHALL更新该Worker的状态为离线
5. THE Orchestrator SHALL定期检测Worker连接的健康状态

### 需求 2: Worker能力管理

**用户故事:** 作为系统管理员，我希望Orchestrator能够维护每个Worker的能力信息，以便进行精确的任务匹配。

#### 验收标准

1. WHEN Worker注册时，THE Orchestrator SHALL接收并存储Worker的能力描述信息
2. WHEN Worker能力更新时，THE Orchestrator SHALL更新存储的能力信息
3. THE Orchestrator SHALL支持基于标签（tag）的能力描述方式
4. THE Orchestrator SHALL提供能力匹配器的扩展接口
5. THE Orchestrator SHALL支持基于大模型的能力匹配方式

### 需求 3: Worker状态跟踪

**用户故事:** 作为调度系统，我需要实时了解Worker的状态，以便将任务分配给可用的Worker。

#### 验收标准

1. THE Orchestrator SHALL维护每个Worker的当前状态（空闲、忙碌、离线）
2. WHEN Worker开始执行任务时，THE Orchestrator SHALL更新该Worker状态为忙碌
3. WHEN Worker完成任务时，THE Orchestrator SHALL更新该Worker状态为空闲
4. WHEN Worker离线时，THE Orchestrator SHALL更新该Worker状态为离线
5. THE Orchestrator SHALL提供查询Worker状态的接口

### 需求 4: 任务模版定义

**用户故事:** 作为系统开发者，我需要在代码中定义任务模版，以便标准化任务的配置和执行方式。

#### 验收标准

1. THE Orchestrator SHALL支持在代码中定义任务模版
2. THE Orchestrator SHALL在任务模版中支持配置需求标签
3. THE Orchestrator SHALL在任务模版中支持配置Worker冗余数量
4. THE Orchestrator SHALL在任务模版中支持配置任务流程定义
5. THE Orchestrator SHALL在任务模版中支持配置错误处理方式

### 需求 5: 任务提交与异步处理

**用户故事:** 作为用户，我希望通过Client提交任务请求并获得任务编号，以便异步查询任务状态和结果。

#### 验收标准

1. WHEN 用户通过Client提交任务时，THE Orchestrator SHALL接收并验证任务请求
2. WHEN 任务基于任务模版创建时，THE Orchestrator SHALL应用模版中的配置
3. THE Orchestrator SHALL支持定时任务的配置和触发
4. WHEN 任务提交成功时，THE Orchestrator SHALL立即返回唯一的任务编号给Client
5. THE Orchestrator SHALL异步处理任务的调度和执行

### 需求 6: 任务调度与分配

**用户故事:** 作为调度系统，我需要根据Worker的能力和状态智能地分配任务，以确保任务被合适的Worker执行。

#### 验收标准

1. WHEN 接收到新任务时，THE Orchestrator SHALL使用能力匹配器识别能力适配的Worker
2. WHEN 识别到多个适配Worker时，THE Orchestrator SHALL使用调度算法选择最优Worker
3. WHEN 任务模版配置Worker冗余时，THE Orchestrator SHALL将任务分配给指定数量的Worker
4. THE Orchestrator SHALL支持将单个任务分配给一个Worker
5. WHEN 所有适配Worker都处于忙碌状态时，THE Orchestrator SHALL将任务加入等待队列

### 需求 7: 工作流任务管理

**用户故事:** 作为用户，我需要提交包含多个子任务的工作流，以便执行复杂的多步骤任务。

#### 验收标准

1. THE Orchestrator SHALL支持创建包含多个子任务的工作流任务
2. THE Orchestrator SHALL存储子任务之间的依赖关系
3. WHEN 上游子任务完成时，THE Orchestrator SHALL检查依赖关系并触发下游子任务的调度
4. THE Orchestrator SHALL监控工作流中所有子任务的执行状态
5. WHEN 工作流中所有子任务完成时，THE Orchestrator SHALL汇总并保留最终结果

### 需求 8: 任务执行与监控

**用户故事:** 作为系统监控者，我需要跟踪任务的执行状态，以便了解任务进展和处理异常情况。

#### 验收标准

1. WHEN 任务分配给Worker后，THE Orchestrator SHALL记录任务的执行状态为进行中
2. WHEN Worker上报任务进度时，THE Orchestrator SHALL更新任务的执行状态
3. IF Worker在执行任务时失败，THEN THE Orchestrator SHALL根据任务模版中的错误处理方式进行处理
4. THE Orchestrator SHALL支持用户根据任务编号查询任务执行状态
5. WHEN 任务执行超时时，THE Orchestrator SHALL标记任务为超时状态

### 需求 9: 结果持久化与查询

**用户故事:** 作为用户，我希望能够根据任务编号查询任务结果，以便在任务完成后获取执行结果。

#### 验收标准

1. WHEN Worker完成任务时，THE Orchestrator SHALL接收Worker上报的执行结果
2. WHEN 任务分配给单个Worker时，THE Orchestrator SHALL持久化存储该Worker的结果
3. WHEN 任务分配给多个Worker时，THE Orchestrator SHALL汇总并持久化存储所有Worker的结果
4. WHEN 用户根据任务编号查询时，THE Orchestrator SHALL返回任务的执行状态和结果
5. THE Orchestrator SHALL保留任务结果的历史记录供后续查询

### 需求 10: 工作记录管理

**用户故事:** 作为平台运营者，我需要保留Worker的工作记录，以便未来进行Worker评价和收益分配。

#### 验收标准

1. WHEN Worker完成任务时，THE Orchestrator SHALL创建工作记录
2. THE Orchestrator SHALL在工作记录中存储Worker标识、任务标识、执行时间和结果状态
3. THE Orchestrator SHALL提供查询Worker历史工作记录的接口
4. THE Orchestrator SHALL提供按时间范围筛选工作记录的功能
5. THE Orchestrator SHALL确保工作记录的持久化存储

### 需求 11: 账户信息查询接口

**用户故事:** 作为用户或Worker运营者，我需要查询与我账户相关的信息，以便了解我的使用情况和统计数据。

#### 验收标准

1. THE Orchestrator SHALL为请求用户提供查询接口
2. THE Orchestrator SHALL为Worker提供查询接口
3. WHEN 用户查询时，THE Orchestrator SHALL返回该用户的任务提交历史和汇总统计信息
4. WHEN Worker查询时，THE Orchestrator SHALL返回该Worker的任务执行历史和汇总统计信息
5. THE Orchestrator SHALL确保用户和Worker只能查询与自己账户相关的信息

### 需求 12: Worker SDK开发支持

**用户故事:** 作为开发者，我希望通过集成SDK方便地实现定制化能力的Worker，以便快速加入网络。

#### 验收标准

1. THE Worker SDK SHALL提供Worker注册的接口实现
2. THE Worker SDK SHALL提供Worker连接管理的接口实现
3. THE Worker SDK SHALL提供任务接收和结果上报的接口实现
4. THE Worker SDK SHALL提供能力声明的配置接口
5. THE Worker SDK SHALL提供开发文档和示例代码

### 需求 13: Orchestrator云部署与扩展

**用户故事:** 作为平台运营者，我需要Orchestrator能够在云服务上部署并快速扩展，以应对不同规模的负载需求。

#### 验收标准

1. THE Orchestrator SHALL支持在主流云服务平台上部署
2. THE Orchestrator SHALL支持水平扩展以处理增加的负载
3. THE Orchestrator SHALL使用负载均衡分配请求到多个实例
4. THE Orchestrator SHALL确保多实例部署时的数据一致性
5. THE Orchestrator SHALL提供监控指标用于自动扩展决策

### 需求 14: 能力匹配扩展性

**用户故事:** 作为系统开发者，我需要能够扩展能力匹配的方式，以适应不同的匹配需求。

#### 验收标准

1. THE Orchestrator SHALL定义能力匹配器的标准接口
2. THE Orchestrator SHALL支持注册多种能力匹配器实现
3. THE Orchestrator SHALL提供基于标签匹配的默认实现
4. THE Orchestrator SHALL提供基于大模型判断的匹配实现
5. WHEN 配置指定匹配器类型时，THE Orchestrator SHALL使用对应的匹配器进行能力判断

### 需求 15: 调度算法可配置

**用户故事:** 作为系统管理员，我希望能够配置不同的调度算法，以优化任务分配策略。

#### 验收标准

1. THE Orchestrator SHALL定义调度器的标准接口
2. THE Orchestrator SHALL支持多种调度算法（如轮询、负载均衡、优先级）
3. THE Orchestrator SHALL提供配置接口选择使用的调度算法
4. WHEN 调度算法配置更新时，THE Orchestrator SHALL应用新的调度策略
5. THE Orchestrator SHALL在调度决策中考虑Worker的状态和能力匹配结果
