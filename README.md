## SHELLY

It's AI in terminal

### Usage

It is meant to not do more/less just what it needs to do, which is intelligence in terminal.

1. shelly follows this following pattern:

   ```shell
       <cmd> | shelly question     ## pipe the output of the command to shelly


       <cmd> 2>&1 | shelly question  ## pipe errors and output to shelly
   ```

2. You can simply ask it any question
   ```shell
       shelly "find command to find all dirs in pwd whose name ends with '_ECR'"
   ```

That's it...
