### Steps to run this sample:
### Configure a [Temporal Server](https://github.com/temporalio/samples-go/tree/main/#how-to-use) (such as Temporal Cloud) with apiKey.


### Run the following command to start the worker
```bash
go run ./autoupgrade
```

### Run the following command to start the example
```bash
go run ./starter 
```


### set  current version
```bash
temporal worker deployment set-current-version --deployment-name test --build-id 1 -y

```
The workflow fails and retries

![Screenshot 2025-10-15 at 15.23.56.png](Screenshot%202025-10-15%20at%2015.23.56.png)

the next execution is stuck and not piked up by any worker

![Screenshot 2025-10-15 at 15.23.51.png](Screenshot%202025-10-15%20at%2015.23.51.png)
